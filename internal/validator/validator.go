package validator

import (
	"fmt"
	"net"
	"net/url"
	"regexp"
	"strings"

	"github.com/baditaflorin/three_js_visualization/internal/config"
)

// ValidationError represents a validation error
type ValidationError struct {
	Field   string
	Value   interface{}
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation failed for '%s': %s", e.Field, e.Message)
}

// CheckRequest represents a validated HTTP check request
type CheckRequest struct {
	URL    string
	Port   int
	Method string
}

// FaviconRequest represents a validated favicon request
type FaviconRequest struct {
	URL string
}

var (
	// URL validation regex (basic sanity check)
	urlRegex = regexp.MustCompile(`^[a-zA-Z0-9\-._~:/?#\[\]@!$&'()*+,;=%]+$`)

	// Hostname validation regex
	hostnameRegex = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?)*$`)

	// Allowed HTTP methods
	allowedMethods = map[string]bool{
		"GET":     true,
		"POST":    true,
		"PUT":     true,
		"DELETE":  true,
		"HEAD":    true,
		"OPTIONS": true,
		"PATCH":   true,
	}
)

// ValidateCheckRequest validates and sanitizes a check request
func ValidateCheckRequest(rawURL string, port int, method string, cfg *config.Config) (*CheckRequest, error) {
	// Validate method
	method = strings.TrimSpace(strings.ToUpper(method))
	if method == "" {
		return nil, &ValidationError{"method", method, "method cannot be empty"}
	}

	if !allowedMethods[method] {
		return nil, &ValidationError{"method", method, "invalid HTTP method"}
	}

	// Validate port
	if port < 1 || port > 65535 {
		return nil, &ValidationError{"port", port, "port must be between 1 and 65535"}
	}

	// Sanitize and validate URL
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return nil, &ValidationError{"url", rawURL, "URL cannot be empty"}
	}

	// Check URL length
	if len(rawURL) > 2048 {
		return nil, &ValidationError{"url", rawURL, "URL exceeds maximum length of 2048 characters"}
	}

	// Add scheme if missing
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		rawURL = "https://" + rawURL
	}

	// Parse and validate URL
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return nil, &ValidationError{"url", rawURL, fmt.Sprintf("invalid URL format: %v", err)}
	}

	// Validate scheme
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return nil, &ValidationError{"url", rawURL, "URL scheme must be http or https"}
	}

	// Validate hostname
	hostname := parsedURL.Hostname()
	if hostname == "" {
		return nil, &ValidationError{"url", rawURL, "URL must have a hostname"}
	}

	// Check for suspicious patterns
	if err := checkSuspiciousPatterns(rawURL); err != nil {
		return nil, err
	}

	// Perform SSRF protection checks if enabled
	if cfg.Security.EnableSSRFProtection {
		if err := validateSSRFProtection(hostname, cfg); err != nil {
			return nil, err
		}
	}

	return &CheckRequest{
		URL:    rawURL,
		Port:   port,
		Method: method,
	}, nil
}

// ValidateFaviconRequest validates and sanitizes a favicon request
func ValidateFaviconRequest(rawURL string, cfg *config.Config) (*FaviconRequest, error) {
	// Sanitize URL
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return nil, &ValidationError{"url", rawURL, "URL cannot be empty"}
	}

	// Check URL length
	if len(rawURL) > 2048 {
		return nil, &ValidationError{"url", rawURL, "URL exceeds maximum length of 2048 characters"}
	}

	// Add scheme if missing (default to https)
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		rawURL = "https://" + rawURL
	}

	// Parse URL
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return nil, &ValidationError{"url", rawURL, fmt.Sprintf("invalid URL format: %v", err)}
	}

	// Validate scheme
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return nil, &ValidationError{"url", rawURL, "URL scheme must be http or https"}
	}

	// Validate hostname
	hostname := parsedURL.Hostname()
	if hostname == "" {
		return nil, &ValidationError{"url", rawURL, "URL must have a hostname"}
	}

	// Check for suspicious patterns
	if err := checkSuspiciousPatterns(rawURL); err != nil {
		return nil, err
	}

	// Perform SSRF protection checks if enabled
	if cfg.Security.EnableSSRFProtection {
		if err := validateSSRFProtection(hostname, cfg); err != nil {
			return nil, err
		}
	}

	return &FaviconRequest{
		URL: rawURL,
	}, nil
}

// validateSSRFProtection performs SSRF protection checks
func validateSSRFProtection(hostname string, cfg *config.Config) error {
	// Resolve hostname to IP addresses
	ips, err := net.LookupIP(hostname)
	if err != nil {
		return &ValidationError{"url", hostname, fmt.Sprintf("failed to resolve hostname: %v", err)}
	}

	if len(ips) == 0 {
		return &ValidationError{"url", hostname, "hostname resolution returned no IP addresses"}
	}

	// Check each resolved IP
	for _, ip := range ips {
		// Block private IPs if configured
		if cfg.Security.BlockPrivateIPs && config.IsPrivateIP(ip) {
			return &ValidationError{
				"url",
				hostname,
				fmt.Sprintf("access to private IP address blocked: %s resolves to %s", hostname, ip),
			}
		}

		// Block cloud metadata IPs if configured
		if cfg.Security.BlockCloudMetadata && config.IsCloudMetadataIP(ip) {
			return &ValidationError{
				"url",
				hostname,
				fmt.Sprintf("access to cloud metadata endpoint blocked: %s resolves to %s", hostname, ip),
			}
		}
	}

	return nil
}

// checkSuspiciousPatterns checks for common SSRF/injection patterns
func checkSuspiciousPatterns(rawURL string) error {
	suspiciousPatterns := []struct {
		pattern string
		message string
	}{
		{"@", "URL contains @ character which may indicate credential injection"},
		{"..", "URL contains .. which may indicate path traversal"},
		{"localhost", "URL contains localhost which is blocked"},
		{"127.0.0.1", "URL contains loopback IP which is blocked"},
		{"0.0.0.0", "URL contains 0.0.0.0 which is blocked"},
		{"[::]", "URL contains IPv6 loopback which is blocked"},
		{"[::1]", "URL contains IPv6 loopback which is blocked"},
	}

	lowerURL := strings.ToLower(rawURL)

	for _, sp := range suspiciousPatterns {
		if strings.Contains(lowerURL, strings.ToLower(sp.pattern)) {
			return &ValidationError{"url", rawURL, sp.message}
		}
	}

	return nil
}

// SanitizeString removes potentially dangerous characters from a string
func SanitizeString(input string) string {
	// Remove null bytes
	input = strings.ReplaceAll(input, "\x00", "")

	// Trim whitespace
	input = strings.TrimSpace(input)

	return input
}

// ValidateAPIKey validates an API key format
func ValidateAPIKey(key string) error {
	key = strings.TrimSpace(key)

	if key == "" {
		return &ValidationError{"api_key", key, "API key cannot be empty"}
	}

	if len(key) < 16 {
		return &ValidationError{"api_key", key, "API key must be at least 16 characters"}
	}

	if len(key) > 128 {
		return &ValidationError{"api_key", key, "API key exceeds maximum length of 128 characters"}
	}

	// Check for basic alphanumeric + dash/underscore
	for _, char := range key {
		if !((char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == '-' || char == '_') {
			return &ValidationError{"api_key", key, "API key contains invalid characters"}
		}
	}

	return nil
}

// ValidateOrigin validates and sanitizes an Origin header
func ValidateOrigin(origin string) (string, error) {
	origin = strings.TrimSpace(origin)

	if origin == "" {
		return "", nil // Empty origin is allowed (some clients don't send it)
	}

	// Parse as URL
	parsed, err := url.Parse(origin)
	if err != nil {
		return "", &ValidationError{"origin", origin, "invalid origin format"}
	}

	// Must have scheme and host
	if parsed.Scheme == "" || parsed.Host == "" {
		return "", &ValidationError{"origin", origin, "origin must have scheme and host"}
	}

	// Reconstruct clean origin
	return fmt.Sprintf("%s://%s", parsed.Scheme, parsed.Host), nil
}

// IsValidHostname checks if a string is a valid hostname
func IsValidHostname(hostname string) bool {
	if len(hostname) > 253 {
		return false
	}

	return hostnameRegex.MatchString(hostname)
}

// IsValidIP checks if a string is a valid IP address
func IsValidIP(ip string) bool {
	return net.ParseIP(ip) != nil
}
