package config

import (
	"os"
	"testing"
)

func TestNew_Success(t *testing.T) {
	// Setup environment variables
	os.Setenv("BOT_TOKEN", "test-token")
	os.Setenv("WEBHOOK", "https://webhook.example.com")
	os.Setenv("TRANSCRIPTION_WEBHOOK", "https://transcription.example.com")
	defer func() {
		os.Unsetenv("BOT_TOKEN")
		os.Unsetenv("WEBHOOK")
		os.Unsetenv("TRANSCRIPTION_WEBHOOK")
	}()

	cfg, err := New()
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if cfg.BotToken != "test-token" {
		t.Errorf("Expected BotToken 'test-token', got '%s'", cfg.BotToken)
	}

	if cfg.CalendarWebhook != "https://webhook.example.com" {
		t.Errorf("Expected CalendarWebhook 'https://webhook.example.com', got '%s'", cfg.CalendarWebhook)
	}

	if cfg.TranscriptionWebhook != "https://transcription.example.com" {
		t.Errorf("Expected TranscriptionWebhook 'https://transcription.example.com', got '%s'", cfg.TranscriptionWebhook)
	}

	// Default value should be "8080"
	if cfg.HealthCheckPort != "8080" {
		t.Errorf("Expected HealthCheckPort '8080', got '%s'", cfg.HealthCheckPort)
	}
}

func TestNew_WithCustomHealthCheckPort(t *testing.T) {
	// Setup environment variables
	os.Setenv("BOT_TOKEN", "test-token")
	os.Setenv("WEBHOOK", "https://webhook.example.com")
	os.Setenv("TRANSCRIPTION_WEBHOOK", "https://transcription.example.com")
	os.Setenv("HEALTH_CHECK_PORT", "9090")
	defer func() {
		os.Unsetenv("BOT_TOKEN")
		os.Unsetenv("WEBHOOK")
		os.Unsetenv("TRANSCRIPTION_WEBHOOK")
		os.Unsetenv("HEALTH_CHECK_PORT")
	}()

	cfg, err := New()
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if cfg.HealthCheckPort != "9090" {
		t.Errorf("Expected HealthCheckPort '9090', got '%s'", cfg.HealthCheckPort)
	}
}

func TestNew_MissingRequiredFields(t *testing.T) {
	tests := []struct {
		name      string
		setupEnv  func()
		cleanupEnv func()
	}{
		{
			name: "missing BOT_TOKEN",
			setupEnv: func() {
				os.Setenv("WEBHOOK", "https://webhook.example.com")
				os.Setenv("TRANSCRIPTION_WEBHOOK", "https://transcription.example.com")
			},
			cleanupEnv: func() {
				os.Unsetenv("WEBHOOK")
				os.Unsetenv("TRANSCRIPTION_WEBHOOK")
			},
		},
		{
			name: "missing WEBHOOK",
			setupEnv: func() {
				os.Setenv("BOT_TOKEN", "test-token")
				os.Setenv("TRANSCRIPTION_WEBHOOK", "https://transcription.example.com")
			},
			cleanupEnv: func() {
				os.Unsetenv("BOT_TOKEN")
				os.Unsetenv("TRANSCRIPTION_WEBHOOK")
			},
		},
		{
			name: "missing TRANSCRIPTION_WEBHOOK",
			setupEnv: func() {
				os.Setenv("BOT_TOKEN", "test-token")
				os.Setenv("WEBHOOK", "https://webhook.example.com")
			},
			cleanupEnv: func() {
				os.Unsetenv("BOT_TOKEN")
				os.Unsetenv("WEBHOOK")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupEnv()
			defer tt.cleanupEnv()

			_, err := New()
			if err == nil {
				t.Error("Expected error for missing required field, got nil")
			}
		})
	}
}
