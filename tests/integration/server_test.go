package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/baditaflorin/three_js_visualization/internal/config"
	"github.com/baditaflorin/three_js_visualization/internal/handlers"
	"github.com/baditaflorin/three_js_visualization/internal/middleware"
	"github.com/baditaflorin/three_js_visualization/internal/server"
)

func setupTestServer() (*httptest.Server, *config.Config) {
	// Set up test configuration
	os.Setenv("SERVER_PORT", "8080")
	os.Setenv("ENVIRONMENT", "development")
	os.Setenv("ALLOWED_ORIGINS", "*")
	os.Setenv("ENABLE_SSRF_PROTECTION", "true")
	os.Setenv("BLOCK_PRIVATE_IPS", "true")

	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	// Create test server
	mux := http.NewServeMux()
	mux.Handle("/health", handlers.NewHealthHandler())
	mux.Handle("/ready", handlers.NewReadinessHandler())
	mux.Handle("/check", handlers.NewCheckHandler(cfg))
	mux.Handle("/get-icon", handlers.NewFaviconHandler(cfg))

	// Apply minimal middleware
	handler := middleware.PanicRecoveryMiddleware(mux)
	handler = middleware.CORSMiddleware(cfg)(handler)

	ts := httptest.NewServer(handler)
	return ts, cfg
}

func TestHealthEndpoint(t *testing.T) {
	ts, _ := setupTestServer()
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/health")
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if result["status"] != "healthy" {
		t.Errorf("Status = %v, want healthy", result["status"])
	}
}

func TestReadinessEndpoint(t *testing.T) {
	ts, _ := setupTestServer()
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/ready")
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
}

func TestCheckEndpoint_ValidRequest(t *testing.T) {
	ts, _ := setupTestServer()
	defer ts.Close()

	payload := map[string]interface{}{
		"url":    "https://example.com",
		"port":   443,
		"method": "GET",
	}

	body, _ := json.Marshal(payload)
	resp, err := http.Post(ts.URL+"/check", "application/json", bytes.NewBuffer(body))
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusBadGateway {
		t.Errorf("Status = %d, want %d or %d", resp.StatusCode, http.StatusOK, http.StatusBadGateway)
	}
}

func TestCheckEndpoint_InvalidMethod(t *testing.T) {
	ts, _ := setupTestServer()
	defer ts.Close()

	// Test with GET instead of POST
	resp, err := http.Get(ts.URL + "/check")
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("Status = %d, want %d", resp.StatusCode, http.StatusMethodNotAllowed)
	}
}

func TestCheckEndpoint_MalformedJSON(t *testing.T) {
	ts, _ := setupTestServer()
	defer ts.Close()

	malformed := bytes.NewBufferString("{invalid json")
	resp, err := http.Post(ts.URL+"/check", "application/json", malformed)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
}

func TestCheckEndpoint_SSRFAttempt(t *testing.T) {
	ts, _ := setupTestServer()
	defer ts.Close()

	tests := []struct {
		name string
		url  string
	}{
		{"Localhost", "localhost"},
		{"Loopback", "127.0.0.1"},
		{"Private IP", "192.168.1.1"},
		{"Metadata", "169.254.169.254"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload := map[string]interface{}{
				"url":    tt.url,
				"port":   80,
				"method": "GET",
			}

			body, _ := json.Marshal(payload)
			resp, err := http.Post(ts.URL+"/check", "application/json", bytes.NewBuffer(body))
			if err != nil {
				t.Fatalf("Request failed: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("%s: Status = %d, want %d (SSRF should be blocked)", tt.name, resp.StatusCode, http.StatusBadRequest)
			}
		})
	}
}

func TestCheckEndpoint_InvalidPort(t *testing.T) {
	ts, _ := setupTestServer()
	defer ts.Close()

	payload := map[string]interface{}{
		"url":    "https://example.com",
		"port":   99999,
		"method": "GET",
	}

	body, _ := json.Marshal(payload)
	resp, err := http.Post(ts.URL+"/check", "application/json", bytes.NewBuffer(body))
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
}

func TestFaviconEndpoint_MissingURL(t *testing.T) {
	ts, _ := setupTestServer()
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/get-icon")
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
}

func TestFaviconEndpoint_InvalidMethod(t *testing.T) {
	ts, _ := setupTestServer()
	defer ts.Close()

	resp, err := http.Post(ts.URL+"/get-icon?url=example.com", "application/json", nil)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("Status = %d, want %d", resp.StatusCode, http.StatusMethodNotAllowed)
	}
}

func TestCORSHeaders(t *testing.T) {
	ts, _ := setupTestServer()
	defer ts.Close()

	req, _ := http.NewRequest("OPTIONS", ts.URL+"/check", nil)
	req.Header.Set("Origin", "https://example.com")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	// Check CORS headers are present
	if resp.Header.Get("Access-Control-Allow-Origin") == "" {
		t.Error("Missing Access-Control-Allow-Origin header")
	}

	if resp.Header.Get("Access-Control-Allow-Methods") == "" {
		t.Error("Missing Access-Control-Allow-Methods header")
	}
}

func TestMain(m *testing.M) {
	code := m.Run()
	cleanupEnv()
	os.Exit(code)
}

func cleanupEnv() {
	vars := []string{
		"SERVER_PORT", "ENVIRONMENT", "API_KEY", "ALLOWED_ORIGINS",
		"ENABLE_SSRF_PROTECTION", "BLOCK_PRIVATE_IPS",
	}
	for _, v := range vars {
		os.Unsetenv(v)
	}
}
