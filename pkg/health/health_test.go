package health

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestNew(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	hc := New(logger)

	if hc == nil {
		t.Fatal("Expected health check to be created, got nil")
	}

	if hc.logger != logger {
		t.Error("Expected logger to be set correctly")
	}

	if !hc.ready.Load() {
		t.Error("Expected health check to be ready by default")
	}

	if hc.startTime.IsZero() {
		t.Error("Expected start time to be set")
	}
}

func TestSetReady(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	hc := New(logger)

	// Initially should be ready
	if !hc.ready.Load() {
		t.Error("Expected initial ready state to be true")
	}

	// Set to not ready
	hc.SetReady(false)
	if hc.ready.Load() {
		t.Error("Expected ready state to be false after SetReady(false)")
	}

	// Set back to ready
	hc.SetReady(true)
	if !hc.ready.Load() {
		t.Error("Expected ready state to be true after SetReady(true)")
	}
}

func TestLivenessHandler(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	hc := New(logger)

	req := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	w := httptest.NewRecorder()

	hc.LivenessHandler(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, resp.StatusCode)
	}

	if contentType := resp.Header.Get("Content-Type"); contentType != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", contentType)
	}

	var result map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if status, ok := result["status"]; !ok || status != "alive" {
		t.Errorf("Expected status 'alive', got '%s'", status)
	}
}

func TestReadinessHandler_Ready(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	hc := New(logger)
	hc.SetReady(true)

	req := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	w := httptest.NewRecorder()

	hc.ReadinessHandler(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var result map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if status, ok := result["status"]; !ok || status != "ready" {
		t.Errorf("Expected status 'ready', got '%s'", status)
	}
}

func TestReadinessHandler_NotReady(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	hc := New(logger)
	hc.SetReady(false)

	req := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	w := httptest.NewRecorder()

	hc.ReadinessHandler(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("Expected status code %d, got %d", http.StatusServiceUnavailable, resp.StatusCode)
	}

	var result map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if status, ok := result["status"]; !ok || status != "not ready" {
		t.Errorf("Expected status 'not ready', got '%s'", status)
	}
}

func TestHealthHandler_Healthy(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	hc := New(logger)
	hc.SetReady(true)

	// Wait a bit to have some uptime
	time.Sleep(10 * time.Millisecond)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	hc.HealthHandler(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var result HealthResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if result.Status != "healthy" {
		t.Errorf("Expected status 'healthy', got '%s'", result.Status)
	}

	if result.Uptime == "" {
		t.Error("Expected uptime to be set")
	}

	if result.Timestamp == "" {
		t.Error("Expected timestamp to be set")
	}

	// Verify timestamp format
	_, err := time.Parse(time.RFC3339, result.Timestamp)
	if err != nil {
		t.Errorf("Expected valid RFC3339 timestamp, got error: %v", err)
	}
}

func TestHealthHandler_NotReady(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	hc := New(logger)
	hc.SetReady(false)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	hc.HealthHandler(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("Expected status code %d, got %d", http.StatusServiceUnavailable, resp.StatusCode)
	}

	var result HealthResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if result.Status != "not ready" {
		t.Errorf("Expected status 'not ready', got '%s'", result.Status)
	}
}

func TestHealthHandler_UptimeIncreases(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	hc := New(logger)

	// First request
	req1 := httptest.NewRequest(http.MethodGet, "/health", nil)
	w1 := httptest.NewRecorder()
	hc.HealthHandler(w1, req1)

	var result1 HealthResponse
	json.NewDecoder(w1.Result().Body).Decode(&result1)

	// Wait and make second request
	time.Sleep(50 * time.Millisecond)

	req2 := httptest.NewRequest(http.MethodGet, "/health", nil)
	w2 := httptest.NewRecorder()
	hc.HealthHandler(w2, req2)

	var result2 HealthResponse
	json.NewDecoder(w2.Result().Body).Decode(&result2)

	// Uptime should be different (and longer)
	if result1.Uptime == result2.Uptime {
		t.Error("Expected uptime to increase between requests")
	}
}

func TestHealthCheck_ConcurrentAccess(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	hc := New(logger)

	// Test concurrent access to SetReady
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func(ready bool) {
			hc.SetReady(ready)
			done <- true
		}(i%2 == 0)
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	// Final state should be deterministic based on last write
	// Just verify no panic occurred
}

func TestHealthCheck_MultipleHandlersConcurrently(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	hc := New(logger)

	done := make(chan bool)

	// Simulate concurrent health check requests
	for i := 0; i < 20; i++ {
		go func() {
			req := httptest.NewRequest(http.MethodGet, "/health", nil)
			w := httptest.NewRecorder()
			hc.HealthHandler(w, req)

			if w.Result().StatusCode != http.StatusOK && w.Result().StatusCode != http.StatusServiceUnavailable {
				t.Errorf("Unexpected status code: %d", w.Result().StatusCode)
			}
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 20; i++ {
		<-done
	}
}
