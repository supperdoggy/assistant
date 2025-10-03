package testutil

import (
	"io"
	"net/http"
	"os"
	"testing"
)

func TestCreateTestLogger(t *testing.T) {
	logger := CreateTestLogger()
	if logger == nil {
		t.Error("Expected logger to be created, got nil")
	}
}

func TestCreateDevelopmentLogger(t *testing.T) {
	logger := CreateDevelopmentLogger(t)
	if logger == nil {
		t.Error("Expected logger to be created, got nil")
	}
}

func TestCreateTempFile(t *testing.T) {
	content := "test content"
	filename, cleanup := CreateTempFile(t, content)
	defer cleanup()

	// Verify file exists
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		t.Error("Expected temp file to exist")
	}

	// Verify content
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("Failed to read temp file: %v", err)
	}

	if string(data) != content {
		t.Errorf("Expected content '%s', got '%s'", content, string(data))
	}

	// Cleanup and verify removal
	cleanup()
	if _, err := os.Stat(filename); !os.IsNotExist(err) {
		t.Error("Expected temp file to be removed after cleanup")
	}
}

func TestMockSuccessWebhook(t *testing.T) {
	responseText := "test response"
	server := MockSuccessWebhook(t, responseText)
	defer server.Close()

	// Make request to mock server
	resp, err := http.Get(server.URL)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read response: %v", err)
	}

	expected := `[{"text":"` + responseText + `"}]`
	if string(body) != expected {
		t.Errorf("Expected body '%s', got '%s'", expected, string(body))
	}
}

func TestMockErrorWebhook(t *testing.T) {
	statusCode := http.StatusInternalServerError
	server := MockErrorWebhook(t, statusCode)
	defer server.Close()

	resp, err := http.Get(server.URL)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != statusCode {
		t.Errorf("Expected status %d, got %d", statusCode, resp.StatusCode)
	}
}

func TestSetEnv(t *testing.T) {
	key := "TEST_ENV_VAR"
	value := "test_value"

	// Ensure env var doesn't exist initially
	os.Unsetenv(key)

	cleanup := SetEnv(t, key, value)
	defer cleanup()

	// Verify it was set
	if got := os.Getenv(key); got != value {
		t.Errorf("Expected env var '%s' to be '%s', got '%s'", key, value, got)
	}

	// Cleanup and verify removal
	cleanup()
	if got := os.Getenv(key); got != "" {
		t.Errorf("Expected env var to be removed, got '%s'", got)
	}
}

func TestSetMultipleEnv(t *testing.T) {
	envVars := map[string]string{
		"TEST_VAR_1": "value1",
		"TEST_VAR_2": "value2",
		"TEST_VAR_3": "value3",
	}

	// Clean up first
	for key := range envVars {
		os.Unsetenv(key)
	}

	cleanup := SetMultipleEnv(t, envVars)
	defer cleanup()

	// Verify all were set
	for key, expected := range envVars {
		if got := os.Getenv(key); got != expected {
			t.Errorf("Expected env var '%s' to be '%s', got '%s'", key, expected, got)
		}
	}

	// Cleanup and verify all removed
	cleanup()
	for key := range envVars {
		if got := os.Getenv(key); got != "" {
			t.Errorf("Expected env var '%s' to be removed, got '%s'", key, got)
		}
	}
}

func TestAssertNoError(t *testing.T) {
	// This should not fail
	AssertNoError(t, nil, "Test message")

	// Testing failure case would cause the test to fail, so we skip it
}

func TestAssertError(t *testing.T) {
	// This should not fail
	AssertError(t, io.EOF, "Test message")

	// Testing failure case would cause the test to fail, so we skip it
}

func TestAssertEqual(t *testing.T) {
	AssertEqual(t, 42, 42, "Numbers should be equal")
	AssertEqual(t, "test", "test", "Strings should be equal")
}

func TestAssertNotEqual(t *testing.T) {
	AssertNotEqual(t, 42, 43, "Numbers should not be equal")
	AssertNotEqual(t, "test1", "test2", "Strings should not be equal")
}

func TestAssertTrue(t *testing.T) {
	AssertTrue(t, true, "Condition should be true")
	AssertTrue(t, 1 == 1, "Expression should be true")
}

func TestAssertFalse(t *testing.T) {
	AssertFalse(t, false, "Condition should be false")
	AssertFalse(t, 1 == 2, "Expression should be false")
}
