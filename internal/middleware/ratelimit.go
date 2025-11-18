package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/baditaflorin/three_js_visualization/internal/config"
	"golang.org/x/time/rate"
)

// RateLimiter provides per-IP and global rate limiting
type RateLimiter struct {
	mu            sync.RWMutex
	limiters      map[string]*rate.Limiter
	globalLimiter *rate.Limiter
	cfg           *config.Config
	cleanup       *time.Ticker
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(cfg *config.Config) *RateLimiter {
	rl := &RateLimiter{
		limiters: make(map[string]*rate.Limiter),
		globalLimiter: rate.NewLimiter(
			rate.Limit(cfg.Limits.RateLimitGlobal)/60, // per second
			cfg.Limits.BurstSize,
		),
		cfg:     cfg,
		cleanup: time.NewTicker(5 * time.Minute),
	}

	// Start cleanup goroutine to remove old limiters
	go rl.cleanupRoutine()

	return rl
}

// getLimiter returns the rate limiter for an IP address
func (rl *RateLimiter) getLimiter(ip string) *rate.Limiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	limiter, exists := rl.limiters[ip]
	if !exists {
		limiter = rate.NewLimiter(
			rate.Limit(rl.cfg.Limits.RateLimitPerIP)/60, // per second
			rl.cfg.Limits.BurstSize,
		)
		rl.limiters[ip] = limiter
	}

	return limiter
}

// cleanupRoutine periodically removes inactive limiters to prevent memory leaks
func (rl *RateLimiter) cleanupRoutine() {
	for range rl.cleanup.C {
		rl.mu.Lock()
		for ip, limiter := range rl.limiters {
			// Remove limiters that haven't been used (have full tokens available)
			if limiter.Tokens() == float64(rl.cfg.Limits.BurstSize) {
				delete(rl.limiters, ip)
			}
		}
		rl.mu.Unlock()
	}
}

// Stop stops the cleanup routine
func (rl *RateLimiter) Stop() {
	rl.cleanup.Stop()
}

// Middleware returns the rate limiting middleware
func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip rate limiting for health checks
		if r.URL.Path == "/health" || r.URL.Path == "/ready" {
			next.ServeHTTP(w, r)
			return
		}

		// Check global rate limit first
		if !rl.globalLimiter.Allow() {
			respondRateLimited(w, "global rate limit exceeded")
			return
		}

		// Extract client IP
		ip := getClientIP(r)

		// Check per-IP rate limit
		limiter := rl.getLimiter(ip)
		if !limiter.Allow() {
			respondRateLimited(w, "rate limit exceeded for your IP")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// getClientIP extracts the client IP address from the request
func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header (common in proxy setups)
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		// Take the first IP in the list
		ips := parseXForwardedFor(xff)
		if len(ips) > 0 {
			return ips[0]
		}
	}

	// Check X-Real-IP header
	xri := r.Header.Get("X-Real-IP")
	if xri != "" {
		return xri
	}

	// Fall back to RemoteAddr
	ip, _, err := parseIPPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

// parseXForwardedFor parses the X-Forwarded-For header
func parseXForwardedFor(xff string) []string {
	var ips []string
	for _, part := range splitComma(xff) {
		if ip := trimSpace(part); ip != "" {
			ips = append(ips, ip)
		}
	}
	return ips
}

// parseIPPort splits an address into IP and port
func parseIPPort(addr string) (string, string, error) {
	for i := len(addr) - 1; i >= 0; i-- {
		if addr[i] == ':' {
			return addr[:i], addr[i+1:], nil
		}
	}
	return addr, "", nil
}

// Helper functions to avoid imports
func splitComma(s string) []string {
	var result []string
	var current string
	for _, ch := range s {
		if ch == ',' {
			result = append(result, current)
			current = ""
		} else {
			current += string(ch)
		}
	}
	if current != "" {
		result = append(result, current)
	}
	return result
}

func trimSpace(s string) string {
	start := 0
	end := len(s)

	for start < end && isSpace(s[start]) {
		start++
	}

	for end > start && isSpace(s[end-1]) {
		end--
	}

	return s[start:end]
}

func isSpace(ch byte) bool {
	return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r'
}

func respondRateLimited(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Retry-After", "60")
	w.WriteHeader(http.StatusTooManyRequests)
	w.Write([]byte(`{"error":"rate_limit_exceeded","message":"` + message + `"}`))
}
