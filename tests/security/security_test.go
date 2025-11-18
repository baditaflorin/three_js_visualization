package security

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/baditaflorin/three_js_visualization/internal/config"
	"github.com/baditaflorin/three_js_visualization/internal/handlers"
	"github.com/baditaflorin/three_js_visualization/internal/middleware"
)

func setupSecureServer() *httptest.Server {
	os.Setenv("SERVER_PORT", "8080")
	os.Setenv("ENVIRONMENT", "production")
	os.Setenv("API_KEY", "test-api-key-1234567890")
	os.Setenv("ALLOWED_ORIGINS", "https://example.com")
	os.Setenv("ENABLE_SSRF_PROTECTION", "true")
	os.Setenv("BLOCK_PRIVATE_IPS", "true")
	os.Setenv("MAX_REQUEST_BODY_SIZE", "1024")

	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	mux := http.NewServeMux()
	mux.Handle("/check", handlers.NewCheckHandler(cfg))

	// Apply security middleware
	handler := middleware.PanicRecoveryMiddleware(mux)
	handler = middleware.SecurityHeadersMiddleware(cfg)(handler)
	handler = middleware.CORSMiddleware(cfg)(handler)
	handler = middleware.RequestSizeLimitMiddleware(cfg)(handler)
	handler = middleware.AuthMiddleware(cfg)(handler)

	return httptest.NewServer(handler)
}

func TestSecurityHeaders(t *testing.T) {
	ts := setupSecureServer()
	defer ts.Close()
	defer cleanupEnv()

	req, _ := http.NewRequest("GET", ts.URL+"/check", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	requiredHeaders := []string{
		"X-Content-Type-Options",
		"X-Frame-Options",
		"X-XSS-Protection",
		"Content-Security-Policy",
		"Referrer-Policy",
	}

	for _, header := range requiredHeaders {
		if resp.Header.Get(header) == "" {
			t.Errorf("Missing security header: %s", header)
		}
	}

	// Check specific values
	if resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Error("X-Content-Type-Options should be 'nosniff'")
	}

	if resp.Header.Get("X-Frame-Options") != "DENY" {
		t.Error("X-Frame-Options should be 'DENY'")
	}
}

func TestAuthenticationRequired(t *testing.T) {
	ts := setupSecureServer()
	defer ts.Close()
	defer cleanupEnv()

	payload := map[string]interface{}{
		"url":    "https://example.com",
		"port":   443,
		"method": "GET",
	}

	body, _ := json.Marshal(payload)

	// Test without API key
	resp, err := http.Post(ts.URL+"/check", "application/json", bytes.NewBuffer(body))
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("Without API key: Status = %d, want %d", resp.StatusCode, http.StatusUnauthorized)
	}
}

func TestAuthenticationWithValidKey(t *testing.T) {
	ts := setupSecureServer()
	defer ts.Close()
	defer cleanupEnv()

	payload := map[string]interface{}{
		"url":    "https://example.com",
		"port":   443,
		"method": "GET",
	}

	body, _ := json.Marshal(payload)

	// Test with valid API key
	req, _ := http.NewRequest("POST", ts.URL+"/check", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", "test-api-key-1234567890")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		t.Error("Valid API key should be accepted")
	}
}

func TestAuthenticationWithInvalidKey(t *testing.T) {
	ts := setupSecureServer()
	defer ts.Close()
	defer cleanupEnv()

	payload := map[string]interface{}{
		"url":    "https://example.com",
		"port":   443,
		"method": "GET",
	}

	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", ts.URL+"/check", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", "wrong-key")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("Invalid API key: Status = %d, want %d", resp.StatusCode, http.StatusUnauthorized)
	}
}

func TestRequestSizeLimit(t *testing.T) {
	ts := setupSecureServer()
	defer ts.Close()
	defer cleanupEnv()

	// Create a large payload that exceeds the limit (1024 bytes)
	largeURL := strings.Repeat("a", 2000)
	payload := map[string]interface{}{
		"url":    largeURL,
		"port":   443,
		"method": "GET",
	}

	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", ts.URL+"/check", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", "test-api-key-1234567890")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	// Should fail due to size limit
	if resp.StatusCode == http.StatusOK {
		t.Error("Large request should be rejected")
	}
}

func TestCORSRestriction(t *testing.T) {
	ts := setupSecureServer()
	defer ts.Close()
	defer cleanupEnv()

	tests := []struct {
		name          string
		origin        string
		shouldAllowed bool
	}{
		{"Allowed origin", "https://example.com", true},
		{"Disallowed origin", "https://evil.com", false},
		{"No origin", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("OPTIONS", ts.URL+"/check", nil)
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}

			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("Request failed: %v", err)
			}
			defer resp.Body.Close()

			corsHeader := resp.Header.Get("Access-Control-Allow-Origin")
			if tt.shouldAllowed && corsHeader != tt.origin {
				t.Errorf("Expected CORS header %s, got %s", tt.origin, corsHeader)
			}
			if !tt.shouldAllowed && corsHeader == tt.origin {
				t.Errorf("Origin %s should not be allowed", tt.origin)
			}
		})
	}
}

func TestSSRFProtectionComprehensive(t *testing.T) {
	ts := setupSecureServer()
	defer ts.Close()
	defer cleanupEnv()

	maliciousURLs := []struct {
		name string
		url  string
	}{
		{"Localhost string", "localhost"},
		{"Loopback IPv4", "127.0.0.1"},
		{"Loopback range", "127.0.0.2"},
		{"Private 10.x", "10.0.0.1"},
		{"Private 192.168.x", "192.168.0.1"},
		{"Private 172.16.x", "172.16.0.1"},
		{"Link local", "169.254.1.1"},
		{"Cloud metadata", "169.254.169.254"},
		{"IPv6 loopback", "[::1]"},
		{"IPv6 localhost", "[0:0:0:0:0:0:0:1]"},
		{"Credential injection", "http://user:pass@example.com"},
		{"Path traversal", "http://example.com/../../etc/passwd"},
	}

	for _, tt := range maliciousURLs {
		t.Run(tt.name, func(t *testing.T) {
			payload := map[string]interface{}{
				"url":    tt.url,
				"port":   80,
				"method": "GET",
			}

			body, _ := json.Marshal(payload)

			req, _ := http.NewRequest("POST", ts.URL+"/check", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-API-Key", "test-api-key-1234567890")

			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("Request failed: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("%s: Should block malicious URL %s, got status %d", tt.name, tt.url, resp.StatusCode)
			}

			var result map[string]interface{}
			json.NewDecoder(resp.Body).Decode(&result)

			if result["error"] != "validation_error" {
				t.Errorf("%s: Expected validation_error, got %v", tt.name, result["error"])
			}
		})
	}
}

func TestSQLInjectionAttempts(t *testing.T) {
	ts := setupSecureServer()
	defer ts.Close()
	defer cleanupEnv()

	// Even though we don't have SQL, test that special chars are handled safely
	injectionAttempts := []string{
		"'; DROP TABLE users--",
		"1' OR '1'='1",
		"admin'--",
		"<script>alert('xss')</script>",
	}

	for _, injection := range injectionAttempts {
		t.Run(injection, func(t *testing.T) {
			payload := map[string]interface{}{
				"url":    "https://example.com/" + injection,
				"port":   443,
				"method": "GET",
			}

			body, _ := json.Marshal(payload)

			req, _ := http.NewRequest("POST", ts.URL+"/check", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-API-Key", "test-api-key-1234567890")

			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("Request failed: %v", err)
			}
			defer resp.Body.Close()

			// Should handle gracefully without crashing
			if resp.StatusCode == http.StatusInternalServerError {
				t.Errorf("Server should handle injection attempt gracefully")
			}
		})
	}
}

func cleanupEnv() {
	vars := []string{
		"SERVER_PORT", "ENVIRONMENT", "API_KEY", "ALLOWED_ORIGINS",
		"ENABLE_SSRF_PROTECTION", "BLOCK_PRIVATE_IPS", "MAX_REQUEST_BODY_SIZE",
	}
	for _, v := range vars {
		os.Unsetenv(v)
	}
}
