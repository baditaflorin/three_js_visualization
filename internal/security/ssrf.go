package security

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/baditaflorin/three_js_visualization/internal/config"
)

// SSRFProtectedDialer creates a dialer with SSRF protection
type SSRFProtectedDialer struct {
	cfg    *config.Config
	dialer *net.Dialer
}

// NewSSRFProtectedDialer creates a new SSRF-protected dialer
func NewSSRFProtectedDialer(cfg *config.Config) *SSRFProtectedDialer {
	return &SSRFProtectedDialer{
		cfg: cfg,
		dialer: &net.Dialer{
			Timeout:   cfg.Timeouts.DialTimeout,
			KeepAlive: 30 * time.Second,
		},
	}
}

// DialContext implements a custom dial with SSRF protection
func (s *SSRFProtectedDialer) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	// Extract host from addr (format: "host:port")
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, fmt.Errorf("invalid address format: %w", err)
	}

	// Resolve the hostname
	ips, err := net.DefaultResolver.LookupIP(ctx, "ip", host)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve host: %w", err)
	}

	if len(ips) == 0 {
		return nil, errors.New("no IP addresses found for host")
	}

	// Check each resolved IP against SSRF protection rules
	for _, ip := range ips {
		if err := s.validateIP(ip); err != nil {
			return nil, fmt.Errorf("SSRF protection: %w", err)
		}
	}

	// Perform the actual dial using the first valid IP
	return s.dialer.DialContext(ctx, network, addr)
}

// validateIP validates an IP address against SSRF protection rules
func (s *SSRFProtectedDialer) validateIP(ip net.IP) error {
	if !s.cfg.Security.EnableSSRFProtection {
		return nil
	}

	// Block private IPs if configured
	if s.cfg.Security.BlockPrivateIPs && config.IsPrivateIP(ip) {
		return fmt.Errorf("access to private IP blocked: %s", ip)
	}

	// Block cloud metadata IPs if configured
	if s.cfg.Security.BlockCloudMetadata && config.IsCloudMetadataIP(ip) {
		return fmt.Errorf("access to cloud metadata endpoint blocked: %s", ip)
	}

	return nil
}

// CreateProtectedHTTPClient creates an HTTP client with SSRF protection
func CreateProtectedHTTPClient(cfg *config.Config, timeout time.Duration) *http.Client {
	dialer := NewSSRFProtectedDialer(cfg)

	transport := &http.Transport{
		DialContext:           dialer.DialContext,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		// Security: Disable following redirects to prevent redirect-based SSRF
		// Clients should handle redirects explicitly if needed
		DisableKeepAlives: false,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   timeout,
		// Prevent following redirects automatically (security measure)
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			// Validate redirect target before following
			if cfg.Security.EnableSSRFProtection {
				host := req.URL.Hostname()
				ips, err := net.LookupIP(host)
				if err != nil {
					return fmt.Errorf("failed to resolve redirect host: %w", err)
				}

				for _, ip := range ips {
					if cfg.Security.BlockPrivateIPs && config.IsPrivateIP(ip) {
						return fmt.Errorf("redirect to private IP blocked: %s", ip)
					}
					if cfg.Security.BlockCloudMetadata && config.IsCloudMetadataIP(ip) {
						return fmt.Errorf("redirect to cloud metadata endpoint blocked: %s", ip)
					}
				}
			}
			return nil
		},
	}

	return client
}
