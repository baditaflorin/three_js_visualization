package validator

import (
	"os"
	"testing"
	"time"

	"github.com/baditaflorin/three_js_visualization/internal/config"
)

func getTestConfig() *config.Config {
	return &config.Config{
		Server: config.ServerConfig{
			Port:         8080,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 10 * time.Second,
			Environment:  "development",
		},
		Security: config.SecurityConfig{
			EnableSSRFProtection: true,
			BlockPrivateIPs:      true,
			BlockCloudMetadata:   true,
			MaxRequestBodySize:   1048576,
			AllowedOrigins:       []string{"*"},
		},
		Limits: config.LimitsConfig{
			RateLimitPerIP:     60,
			RateLimitGlobal:    1000,
			MaxConcurrentConns: 100,
			BurstSize:          10,
		},
		Timeouts: config.TimeoutsConfig{
			CheckRequest: 5 * time.Second,
			FaviconFetch: 8 * time.Second,
			DialTimeout:  3 * time.Second,
		},
	}
}

func TestValidateCheckRequest_Valid(t *testing.T) {
	cfg := getTestConfig()
	// Disable SSRF protection for these tests (DNS may not be available)
	cfg.Security.EnableSSRFProtection = false

	tests := []struct {
		name   string
		url    string
		port   int
		method string
	}{
		{"HTTPS with port", "https://example.com", 443, "GET"},
		{"HTTP with port", "http://example.com", 80, "POST"},
		{"Without scheme", "example.com", 443, "GET"},
		{"With path", "https://example.com/path", 443, "GET"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ValidateCheckRequest(tt.url, tt.port, tt.method, cfg)
			if err != nil {
				t.Errorf("ValidateCheckRequest() failed: %v", err)
			}
			if result == nil {
				t.Error("ValidateCheckRequest() returned nil result")
			}
			if result.Method != tt.method {
				t.Errorf("Method = %s, want %s", result.Method, tt.method)
			}
		})
	}
}

func TestValidateCheckRequest_InvalidPort(t *testing.T) {
	cfg := getTestConfig()

	tests := []struct {
		name string
		port int
	}{
		{"Port too low", 0},
		{"Port too high", 99999},
		{"Negative port", -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ValidateCheckRequest("https://example.com", tt.port, "GET", cfg)
			if err == nil {
				t.Error("ValidateCheckRequest() should fail for invalid port")
			}
		})
	}
}

func TestValidateCheckRequest_InvalidMethod(t *testing.T) {
	cfg := getTestConfig()

	tests := []string{
		"INVALID",
		"TRACE",
		"CONNECT",
		"",
	}

	for _, method := range tests {
		t.Run(method, func(t *testing.T) {
			_, err := ValidateCheckRequest("https://example.com", 443, method, cfg)
			if err == nil {
				t.Errorf("ValidateCheckRequest() should fail for method %s", method)
			}
		})
	}
}

func TestValidateCheckRequest_SSRFProtection(t *testing.T) {
	cfg := getTestConfig()

	tests := []struct {
		name string
		url  string
	}{
		{"Localhost", "http://localhost"},
		{"Loopback IP", "http://127.0.0.1"},
		{"Private IP 10.x", "http://10.0.0.1"},
		{"Private IP 192.168.x", "http://192.168.1.1"},
		{"Private IP 172.16.x", "http://172.16.0.1"},
		{"Cloud metadata", "http://169.254.169.254"},
		{"IPv6 loopback", "http://[::1]"},
		{"Credential injection", "http://user:pass@example.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ValidateCheckRequest(tt.url, 80, "GET", cfg)
			if err == nil {
				t.Errorf("ValidateCheckRequest() should block %s", tt.url)
			}
		})
	}
}

func TestValidateCheckRequest_PublicURLsAllowed(t *testing.T) {
	cfg := getTestConfig()
	// Disable SSRF protection for these tests (DNS may not be available)
	cfg.Security.EnableSSRFProtection = false

	tests := []string{
		"https://google.com",
		"https://github.com",
		"https://cloudflare.com",
		"https://1.1.1.1",
		"https://8.8.8.8",
	}

	for _, url := range tests {
		t.Run(url, func(t *testing.T) {
			_, err := ValidateCheckRequest(url, 443, "GET", cfg)
			if err != nil {
				t.Errorf("ValidateCheckRequest() should allow %s: %v", url, err)
			}
		})
	}
}

func TestValidateFaviconRequest(t *testing.T) {
	cfg := getTestConfig()
	// Disable SSRF protection for non-error tests (DNS may not be available)
	cfgNoSSRF := getTestConfig()
	cfgNoSSRF.Security.EnableSSRFProtection = false

	tests := []struct {
		name    string
		url     string
		wantErr bool
		useSSRF bool
	}{
		{"Valid HTTPS", "https://example.com", false, false},
		{"Valid HTTP", "http://example.com", false, false},
		{"Without scheme", "example.com", false, false},
		{"Empty URL", "", true, false},
		{"Localhost", "localhost", true, true},
		{"Private IP", "192.168.1.1", true, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testCfg := cfgNoSSRF
			if tt.useSSRF {
				testCfg = cfg
			}
			_, err := ValidateFaviconRequest(tt.url, testCfg)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateFaviconRequest() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateAPIKey(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		wantErr bool
	}{
		{"Valid key", "abcdef1234567890", false},
		{"Valid with dashes", "abcd-efgh-1234-5678", false},
		{"Too short", "short", true},
		{"Empty", "", true},
		{"Too long", string(make([]byte, 200)), true},
		{"Invalid chars", "key@#$%", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateAPIKey(tt.key)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateAPIKey() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateOrigin(t *testing.T) {
	tests := []struct {
		name    string
		origin  string
		want    string
		wantErr bool
	}{
		{"Valid HTTPS", "https://example.com", "https://example.com", false},
		{"Valid HTTP", "http://example.com", "http://example.com", false},
		{"With port", "https://example.com:8080", "https://example.com:8080", false},
		{"Empty", "", "", false},
		{"Invalid format", "not-a-url", "", true},
		{"No scheme", "example.com", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ValidateOrigin(tt.origin)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateOrigin() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ValidateOrigin() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSanitizeString(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"normal", "normal"},
		{"  spaces  ", "spaces"},
		{"null\x00byte", "nullbyte"},
		{"  multiple\x00\x00nulls  ", "multiplenulls"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := SanitizeString(tt.input)
			if got != tt.want {
				t.Errorf("SanitizeString() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
