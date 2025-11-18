package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/baditaflorin/three_js_visualization/internal/config"
	"github.com/baditaflorin/three_js_visualization/internal/security"
	"github.com/baditaflorin/three_js_visualization/internal/validator"
)

// CheckHandler handles HTTP check requests
type CheckHandler struct {
	cfg    *config.Config
	client *http.Client
}

// NewCheckHandler creates a new check handler
func NewCheckHandler(cfg *config.Config) *CheckHandler {
	return &CheckHandler{
		cfg:    cfg,
		client: security.CreateProtectedHTTPClient(cfg, cfg.Timeouts.CheckRequest),
	}
}

// checkRequestPayload represents the incoming JSON payload
type checkRequestPayload struct {
	URL    string `json:"url"`
	Port   int    `json:"port"`
	Method string `json:"method"`
}

// checkResponse represents the response
type checkResponse struct {
	Status  string `json:"status"`
	Code    int    `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
	URL     string `json:"url,omitempty"`
	Time    string `json:"time,omitempty"`
}

// errorResponse represents an error response
type errorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}

// ServeHTTP handles the check request
func (h *CheckHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Only accept POST requests
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "method_not_allowed", "only POST requests are allowed")
		return
	}

	// Parse and validate request
	var payload checkRequestPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_json", "failed to parse JSON body")
		return
	}

	// Validate the request using the validator
	validated, err := validator.ValidateCheckRequest(payload.URL, payload.Port, payload.Method, h.cfg)
	if err != nil {
		if validationErr, ok := err.(*validator.ValidationError); ok {
			respondError(w, http.StatusBadRequest, "validation_error", validationErr.Message)
		} else {
			respondError(w, http.StatusBadRequest, "validation_error", "request validation failed")
		}
		return
	}

	// Construct the target URL
	targetURL := constructTargetURL(validated.URL, validated.Port)

	// Perform the HTTP check
	ctx, cancel := context.WithTimeout(r.Context(), h.cfg.Timeouts.CheckRequest)
	defer cancel()

	result, err := h.performCheck(ctx, targetURL, validated.Method)
	if err != nil {
		respondError(w, http.StatusBadGateway, "check_failed", "failed to perform check")
		return
	}

	// Return success response
	respondJSON(w, http.StatusOK, result)
}

// performCheck performs the actual HTTP check
func (h *CheckHandler) performCheck(ctx context.Context, targetURL, method string) (*checkResponse, error) {
	startTime := time.Now()

	// Create request
	req, err := http.NewRequestWithContext(ctx, method, targetURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set a user agent to identify the proxy
	req.Header.Set("User-Agent", "GlowdropProxy/1.0")

	// Perform the request
	resp, err := h.client.Do(req)
	if err != nil {
		return &checkResponse{
			Status:  "error",
			Message: "connection failed",
			URL:     targetURL,
			Time:    time.Since(startTime).String(),
		}, nil
	}
	defer resp.Body.Close()

	// Discard response body (we only care about status)
	io.Copy(io.Discard, resp.Body)

	return &checkResponse{
		Status:  "success",
		Code:    resp.StatusCode,
		Message: http.StatusText(resp.StatusCode),
		URL:     targetURL,
		Time:    time.Since(startTime).String(),
	}, nil
}

// constructTargetURL constructs the target URL with port
func constructTargetURL(baseURL string, port int) string {
	// Parse the base URL to get scheme and host
	// The validator already ensures this is a valid URL
	// For standard ports (80, 443), we don't need to add them explicitly

	// Determine if we need to add the port
	if (port == 80 && len(baseURL) > 7 && baseURL[:7] == "http://") ||
		(port == 443 && len(baseURL) > 8 && baseURL[:8] == "https://") {
		// Standard port, don't add it
		return baseURL
	}

	// Non-standard port, need to add it
	// Find where to insert the port (after the host, before any path)
	schemeEnd := 0
	if len(baseURL) > 8 && baseURL[:8] == "https://" {
		schemeEnd = 8
	} else if len(baseURL) > 7 && baseURL[:7] == "http://" {
		schemeEnd = 7
	}

	// Find the end of the host (first '/' or '?' after scheme)
	hostEnd := len(baseURL)
	for i := schemeEnd; i < len(baseURL); i++ {
		if baseURL[i] == '/' || baseURL[i] == '?' {
			hostEnd = i
			break
		}
	}

	// Construct URL with port
	return baseURL[:hostEnd] + fmt.Sprintf(":%d", port) + baseURL[hostEnd:]
}

// respondError sends an error response
func respondError(w http.ResponseWriter, statusCode int, errorCode, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(errorResponse{
		Error:   errorCode,
		Message: message,
	})
}

// respondJSON sends a JSON response
func respondJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}
