package config

import (
	"net"
	"os"
	"testing"
	"time"
)

func TestLoadConfig(t *testing.T) {
	// Set up environment
	os.Setenv("SERVER_PORT", "8080")
	os.Setenv("ENVIRONMENT", "development")
	os.Setenv("ALLOWED_ORIGINS", "*")
	os.Setenv("ENABLE_SSRF_PROTECTION", "true")
	defer cleanEnv()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if cfg.Server.Port != 8080 {
		t.Errorf("Port = %d, want 8080", cfg.Server.Port)
	}

	if cfg.Server.Environment != "development" {
		t.Errorf("Environment = %s, want development", cfg.Server.Environment)
	}
}

func TestConfigValidation_InvalidPort(t *testing.T) {
	cfg := &Config{
		Server: ServerConfig{
			Port:        99999, // Invalid port
			Environment: "development",
		},
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("Validate() should fail for invalid port")
	}

	if _, ok := err.(*ValidationError); !ok {
		t.Error("Error should be ValidationError")
	}
}

func TestConfigValidation_ProductionAPIKey(t *testing.T) {
	cfg := &Config{
		Server: ServerConfig{
			Port:        8080,
			Environment: "production",
		},
		Security: SecurityConfig{
			APIKey: "", // Missing API key
		},
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("Validate() should fail when API key is missing in production")
	}
}

func TestConfigValidation_ProductionCORS(t *testing.T) {
	cfg := &Config{
		Server: ServerConfig{
			Port:        8080,
			Environment: "production",
			ReadTimeout: 5 * time.Second,
			WriteTimeout: 20 * time.Second,
		},
		Security: SecurityConfig{
			APIKey:             "test-api-key-12345",
			AllowedOrigins:     []string{"*"}, // Wildcard not allowed in production
			MaxRequestBodySize: 1048576,
		},
		Limits: LimitsConfig{
			RateLimitPerIP:  60,
			RateLimitGlobal: 1000,
			MaxConcurrentConns: 100,
			BurstSize: 10,
		},
		Timeouts: TimeoutsConfig{
			CheckRequest: 5 * time.Second,
			FaviconFetch: 8 * time.Second,
			DialTimeout: 3 * time.Second,
		},
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("Validate() should fail for wildcard CORS in production")
	}
}

func TestIsPrivateIP(t *testing.T) {
	tests := []struct {
		ip       string
		isPrivate bool
	}{
		{"10.0.0.1", true},
		{"172.16.0.1", true},
		{"192.168.1.1", true},
		{"127.0.0.1", true},
		{"8.8.8.8", false},
		{"1.1.1.1", false},
	}

	for _, tt := range tests {
		t.Run(tt.ip, func(t *testing.T) {
			ip := parseIP(tt.ip)
			result := IsPrivateIP(ip)
			if result != tt.isPrivate {
				t.Errorf("IsPrivateIP(%s) = %v, want %v", tt.ip, result, tt.isPrivate)
			}
		})
	}
}

func TestIsCloudMetadataIP(t *testing.T) {
	tests := []struct {
		ip         string
		isMetadata bool
	}{
		{"169.254.169.254", true},
		{"8.8.8.8", false},
		{"127.0.0.1", false},
	}

	for _, tt := range tests {
		t.Run(tt.ip, func(t *testing.T) {
			ip := parseIP(tt.ip)
			result := IsCloudMetadataIP(ip)
			if result != tt.isMetadata {
				t.Errorf("IsCloudMetadataIP(%s) = %v, want %v", tt.ip, result, tt.isMetadata)
			}
		})
	}
}

func TestIsOriginAllowed(t *testing.T) {
	cfg := &Config{
		Security: SecurityConfig{
			AllowedOrigins: []string{"https://example.com", "https://app.example.com"},
		},
	}

	tests := []struct {
		origin  string
		allowed bool
	}{
		{"https://example.com", true},
		{"https://app.example.com", true},
		{"https://evil.com", false},
		{"http://example.com", false},
	}

	for _, tt := range tests {
		t.Run(tt.origin, func(t *testing.T) {
			result := cfg.IsOriginAllowed(tt.origin)
			if result != tt.allowed {
				t.Errorf("IsOriginAllowed(%s) = %v, want %v", tt.origin, result, tt.allowed)
			}
		})
	}
}

func cleanEnv() {
	vars := []string{
		"SERVER_PORT", "ENVIRONMENT", "API_KEY", "ALLOWED_ORIGINS",
		"ENABLE_SSRF_PROTECTION", "BLOCK_PRIVATE_IPS", "BLOCK_CLOUD_METADATA",
		"MAX_REQUEST_BODY_SIZE", "RATE_LIMIT_PER_IP", "RATE_LIMIT_GLOBAL",
	}
	for _, v := range vars {
		os.Unsetenv(v)
	}
}

func parseIP(s string) net.IP {
	return net.ParseIP(s)
}
