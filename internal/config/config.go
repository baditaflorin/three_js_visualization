package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all application configuration
type Config struct {
	Server   ServerConfig
	Security SecurityConfig
	Limits   LimitsConfig
	Timeouts TimeoutsConfig
}

// ServerConfig holds server-related configuration
type ServerConfig struct {
	Port         int
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
	Environment  string // development, staging, production
}

// SecurityConfig holds security-related configuration
type SecurityConfig struct {
	APIKey              string
	AllowedOrigins      []string
	EnableSSRFProtection bool
	BlockPrivateIPs     bool
	BlockCloudMetadata  bool
	MaxRequestBodySize  int64 // bytes
}

// LimitsConfig holds rate limiting and resource limits
type LimitsConfig struct {
	RateLimitPerIP     int           // requests per minute per IP
	RateLimitGlobal    int           // total requests per minute
	MaxConcurrentConns int           // maximum concurrent connections
	BurstSize          int           // burst allowance for rate limiter
}

// TimeoutsConfig holds timeout configurations for external requests
type TimeoutsConfig struct {
	CheckRequest time.Duration
	FaviconFetch time.Duration
	DialTimeout  time.Duration
}

// ValidationError represents a configuration validation error
type ValidationError struct {
	Field   string
	Value   interface{}
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("config validation failed for '%s': %s (got: %v)", e.Field, e.Message, e.Value)
}

// Load loads and validates configuration from environment variables
func Load() (*Config, error) {
	cfg := &Config{}

	// Load server configuration
	if err := loadServerConfig(&cfg.Server); err != nil {
		return nil, fmt.Errorf("loading server config: %w", err)
	}

	// Load security configuration
	if err := loadSecurityConfig(&cfg.Security); err != nil {
		return nil, fmt.Errorf("loading security config: %w", err)
	}

	// Load limits configuration
	if err := loadLimitsConfig(&cfg.Limits); err != nil {
		return nil, fmt.Errorf("loading limits config: %w", err)
	}

	// Load timeouts configuration
	if err := loadTimeoutsConfig(&cfg.Timeouts); err != nil {
		return nil, fmt.Errorf("loading timeouts config: %w", err)
	}

	// Validate the complete configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validating config: %w", err)
	}

	return cfg, nil
}

func loadServerConfig(cfg *ServerConfig) error {
	var err error

	// Port (required)
	portStr := getEnvOrDefault("SERVER_PORT", "8080")
	cfg.Port, err = strconv.Atoi(portStr)
	if err != nil {
		return &ValidationError{"SERVER_PORT", portStr, "must be a valid integer"}
	}

	// Timeouts
	cfg.ReadTimeout = getDurationEnv("SERVER_READ_TIMEOUT", 5*time.Second)
	cfg.WriteTimeout = getDurationEnv("SERVER_WRITE_TIMEOUT", 10*time.Second)
	cfg.IdleTimeout = getDurationEnv("SERVER_IDLE_TIMEOUT", 120*time.Second)

	// Environment
	cfg.Environment = getEnvOrDefault("ENVIRONMENT", "development")

	return nil
}

func loadSecurityConfig(cfg *SecurityConfig) error {
	// API Key (required in production)
	cfg.APIKey = os.Getenv("API_KEY")

	// Allowed origins (comma-separated)
	originsStr := getEnvOrDefault("ALLOWED_ORIGINS", "*")
	if originsStr == "*" {
		cfg.AllowedOrigins = []string{"*"}
	} else {
		cfg.AllowedOrigins = strings.Split(originsStr, ",")
		for i := range cfg.AllowedOrigins {
			cfg.AllowedOrigins[i] = strings.TrimSpace(cfg.AllowedOrigins[i])
		}
	}

	// SSRF protection (enabled by default)
	cfg.EnableSSRFProtection = getBoolEnv("ENABLE_SSRF_PROTECTION", true)
	cfg.BlockPrivateIPs = getBoolEnv("BLOCK_PRIVATE_IPS", true)
	cfg.BlockCloudMetadata = getBoolEnv("BLOCK_CLOUD_METADATA", true)

	// Max request body size (default 1MB)
	maxSizeStr := getEnvOrDefault("MAX_REQUEST_BODY_SIZE", "1048576")
	maxSize, err := strconv.ParseInt(maxSizeStr, 10, 64)
	if err != nil {
		return &ValidationError{"MAX_REQUEST_BODY_SIZE", maxSizeStr, "must be a valid integer"}
	}
	cfg.MaxRequestBodySize = maxSize

	return nil
}

func loadLimitsConfig(cfg *LimitsConfig) error {
	var err error

	// Rate limits
	rateLimitIPStr := getEnvOrDefault("RATE_LIMIT_PER_IP", "60")
	cfg.RateLimitPerIP, err = strconv.Atoi(rateLimitIPStr)
	if err != nil {
		return &ValidationError{"RATE_LIMIT_PER_IP", rateLimitIPStr, "must be a valid integer"}
	}

	rateLimitGlobalStr := getEnvOrDefault("RATE_LIMIT_GLOBAL", "1000")
	cfg.RateLimitGlobal, err = strconv.Atoi(rateLimitGlobalStr)
	if err != nil {
		return &ValidationError{"RATE_LIMIT_GLOBAL", rateLimitGlobalStr, "must be a valid integer"}
	}

	// Concurrent connections
	maxConnsStr := getEnvOrDefault("MAX_CONCURRENT_CONNECTIONS", "100")
	cfg.MaxConcurrentConns, err = strconv.Atoi(maxConnsStr)
	if err != nil {
		return &ValidationError{"MAX_CONCURRENT_CONNECTIONS", maxConnsStr, "must be a valid integer"}
	}

	// Burst size
	burstStr := getEnvOrDefault("RATE_LIMIT_BURST", "10")
	cfg.BurstSize, err = strconv.Atoi(burstStr)
	if err != nil {
		return &ValidationError{"RATE_LIMIT_BURST", burstStr, "must be a valid integer"}
	}

	return nil
}

func loadTimeoutsConfig(cfg *TimeoutsConfig) error {
	cfg.CheckRequest = getDurationEnv("TIMEOUT_CHECK_REQUEST", 5*time.Second)
	cfg.FaviconFetch = getDurationEnv("TIMEOUT_FAVICON_FETCH", 8*time.Second)
	cfg.DialTimeout = getDurationEnv("TIMEOUT_DIAL", 3*time.Second)

	return nil
}

// Validate performs comprehensive validation of the configuration
func (c *Config) Validate() error {
	// Validate server port
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return &ValidationError{"SERVER_PORT", c.Server.Port, "must be between 1 and 65535"}
	}

	// Validate environment
	validEnvs := map[string]bool{"development": true, "staging": true, "production": true}
	if !validEnvs[c.Server.Environment] {
		return &ValidationError{"ENVIRONMENT", c.Server.Environment, "must be one of: development, staging, production"}
	}

	// Require API key in production
	if c.Server.Environment == "production" && c.Security.APIKey == "" {
		return &ValidationError{"API_KEY", "", "API key is required in production environment"}
	}

	// Validate origins
	if c.Server.Environment == "production" && len(c.Security.AllowedOrigins) == 1 && c.Security.AllowedOrigins[0] == "*" {
		return &ValidationError{"ALLOWED_ORIGINS", "*", "wildcard CORS is not allowed in production"}
	}

	// Validate allowed origins format
	for _, origin := range c.Security.AllowedOrigins {
		if origin != "*" && !strings.HasPrefix(origin, "http://") && !strings.HasPrefix(origin, "https://") {
			return &ValidationError{"ALLOWED_ORIGINS", origin, "must start with http:// or https://"}
		}
	}

	// Validate request body size
	if c.Security.MaxRequestBodySize < 1024 || c.Security.MaxRequestBodySize > 10*1024*1024 {
		return &ValidationError{"MAX_REQUEST_BODY_SIZE", c.Security.MaxRequestBodySize, "must be between 1KB and 10MB"}
	}

	// Validate rate limits
	if c.Limits.RateLimitPerIP < 1 {
		return &ValidationError{"RATE_LIMIT_PER_IP", c.Limits.RateLimitPerIP, "must be at least 1"}
	}

	if c.Limits.RateLimitGlobal < c.Limits.RateLimitPerIP {
		return &ValidationError{"RATE_LIMIT_GLOBAL", c.Limits.RateLimitGlobal, "must be greater than or equal to RATE_LIMIT_PER_IP"}
	}

	if c.Limits.MaxConcurrentConns < 1 {
		return &ValidationError{"MAX_CONCURRENT_CONNECTIONS", c.Limits.MaxConcurrentConns, "must be at least 1"}
	}

	if c.Limits.BurstSize < 1 {
		return &ValidationError{"RATE_LIMIT_BURST", c.Limits.BurstSize, "must be at least 1"}
	}

	// Validate timeouts
	if c.Server.ReadTimeout < 1*time.Second || c.Server.ReadTimeout > 60*time.Second {
		return &ValidationError{"SERVER_READ_TIMEOUT", c.Server.ReadTimeout, "must be between 1s and 60s"}
	}

	if c.Server.WriteTimeout < 1*time.Second || c.Server.WriteTimeout > 60*time.Second {
		return &ValidationError{"SERVER_WRITE_TIMEOUT", c.Server.WriteTimeout, "must be between 1s and 60s"}
	}

	// Ensure write timeout is greater than request timeouts
	maxRequestTimeout := c.Timeouts.CheckRequest
	if c.Timeouts.FaviconFetch > maxRequestTimeout {
		maxRequestTimeout = c.Timeouts.FaviconFetch
	}

	if c.Server.WriteTimeout <= maxRequestTimeout {
		return &ValidationError{
			"SERVER_WRITE_TIMEOUT",
			c.Server.WriteTimeout,
			fmt.Sprintf("must be greater than max request timeout (%v)", maxRequestTimeout),
		}
	}

	return nil
}

// IsProduction returns true if running in production environment
func (c *Config) IsProduction() bool {
	return c.Server.Environment == "production"
}

// IsDevelopment returns true if running in development environment
func (c *Config) IsDevelopment() bool {
	return c.Server.Environment == "development"
}

// GetListenAddress returns the formatted listen address
func (c *Config) GetListenAddress() string {
	return fmt.Sprintf(":%d", c.Server.Port)
}

// IsOriginAllowed checks if the given origin is in the allowed list
func (c *Config) IsOriginAllowed(origin string) bool {
	// If wildcard is allowed
	for _, allowed := range c.Security.AllowedOrigins {
		if allowed == "*" {
			return true
		}
		if allowed == origin {
			return true
		}
	}
	return false
}

// Helper functions

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getBoolEnv(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	value = strings.ToLower(value)
	return value == "true" || value == "1" || value == "yes" || value == "on"
}

func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	// Try parsing as duration string (e.g., "5s", "10m")
	if duration, err := time.ParseDuration(value); err == nil {
		return duration
	}

	// Try parsing as seconds integer
	if seconds, err := strconv.Atoi(value); err == nil {
		return time.Duration(seconds) * time.Second
	}

	return defaultValue
}

// IsPrivateIP checks if an IP address is in a private range
func IsPrivateIP(ip net.IP) bool {
	if ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return true
	}

	privateRanges := []string{
		"10.0.0.0/8",      // RFC1918
		"172.16.0.0/12",   // RFC1918
		"192.168.0.0/16",  // RFC1918
		"fc00::/7",        // RFC4193 (IPv6 ULA)
		"fe80::/10",       // RFC4291 (IPv6 link-local)
	}

	for _, cidr := range privateRanges {
		_, block, _ := net.ParseCIDR(cidr)
		if block.Contains(ip) {
			return true
		}
	}

	return false
}

// IsCloudMetadataIP checks if an IP is a known cloud metadata endpoint
func IsCloudMetadataIP(ip net.IP) bool {
	metadataIPs := []string{
		"169.254.169.254", // AWS, Azure, GCP metadata
		"fd00:ec2::254",   // AWS IPv6 metadata
	}

	ipStr := ip.String()
	for _, metaIP := range metadataIPs {
		if ipStr == metaIP {
			return true
		}
	}

	return false
}
