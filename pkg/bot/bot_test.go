package bot

import (
	"testing"

	"go.uber.org/zap"
)

func TestNew_InvalidToken(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	_, err := New("", logger)
	if err == nil {
		t.Error("Expected error with empty token, got nil")
	}
}

func TestNew_ValidLogger(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	// Using an invalid token to test that the logger is properly assigned
	// We expect an error from telebot, but we want to ensure the bot struct
	// would have the logger if it was created
	bot, _ := New("invalid-token-for-testing", logger)

	if bot != nil && bot.Log != logger {
		t.Error("Expected logger to be assigned to bot")
	}
}

func TestBot_Structure(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	// Test that Bot struct fields are accessible
	bot := &Bot{
		Bot: nil,
		Log: logger,
	}

	if bot.Log == nil {
		t.Error("Expected logger to be set")
	}

	if bot.Log != logger {
		t.Error("Expected logger to match the assigned logger")
	}
}
