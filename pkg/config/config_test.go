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
	os.Setenv("WHITE_LIST", "12345,67890")
	defer func() {
		os.Unsetenv("BOT_TOKEN")
		os.Unsetenv("WEBHOOK")
		os.Unsetenv("TRANSCRIPTION_WEBHOOK")
		os.Unsetenv("WHITE_LIST")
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

	if len(cfg.WhiteList) != 2 {
		t.Errorf("Expected WhiteList length 2, got %d", len(cfg.WhiteList))
	}

	if cfg.WhiteList[0] != "12345" || cfg.WhiteList[1] != "67890" {
		t.Errorf("Expected WhiteList ['12345', '67890'], got %v", cfg.WhiteList)
	}
}

func TestNew_WithCustomHealthCheckPort(t *testing.T) {
	// Setup environment variables
	os.Setenv("BOT_TOKEN", "test-token")
	os.Setenv("WEBHOOK", "https://webhook.example.com")
	os.Setenv("TRANSCRIPTION_WEBHOOK", "https://transcription.example.com")
	os.Setenv("WHITE_LIST", "12345")
	os.Setenv("HEALTH_CHECK_PORT", "9090")
	defer func() {
		os.Unsetenv("BOT_TOKEN")
		os.Unsetenv("WEBHOOK")
		os.Unsetenv("TRANSCRIPTION_WEBHOOK")
		os.Unsetenv("WHITE_LIST")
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
				os.Setenv("WHITE_LIST", "12345")
			},
			cleanupEnv: func() {
				os.Unsetenv("WEBHOOK")
				os.Unsetenv("TRANSCRIPTION_WEBHOOK")
				os.Unsetenv("WHITE_LIST")
			},
		},
		{
			name: "missing WEBHOOK",
			setupEnv: func() {
				os.Setenv("BOT_TOKEN", "test-token")
				os.Setenv("TRANSCRIPTION_WEBHOOK", "https://transcription.example.com")
				os.Setenv("WHITE_LIST", "12345")
			},
			cleanupEnv: func() {
				os.Unsetenv("BOT_TOKEN")
				os.Unsetenv("TRANSCRIPTION_WEBHOOK")
				os.Unsetenv("WHITE_LIST")
			},
		},
		{
			name: "missing TRANSCRIPTION_WEBHOOK",
			setupEnv: func() {
				os.Setenv("BOT_TOKEN", "test-token")
				os.Setenv("WEBHOOK", "https://webhook.example.com")
				os.Setenv("WHITE_LIST", "12345")
			},
			cleanupEnv: func() {
				os.Unsetenv("BOT_TOKEN")
				os.Unsetenv("WEBHOOK")
				os.Unsetenv("WHITE_LIST")
			},
		},
		{
			name: "missing WHITE_LIST",
			setupEnv: func() {
				os.Setenv("BOT_TOKEN", "test-token")
				os.Setenv("WEBHOOK", "https://webhook.example.com")
				os.Setenv("TRANSCRIPTION_WEBHOOK", "https://transcription.example.com")
			},
			cleanupEnv: func() {
				os.Unsetenv("BOT_TOKEN")
				os.Unsetenv("WEBHOOK")
				os.Unsetenv("TRANSCRIPTION_WEBHOOK")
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
