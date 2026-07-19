package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/supperdoggy/SmartHomeServer/assistant-bot/pkg/bot"
	"github.com/supperdoggy/SmartHomeServer/assistant-bot/pkg/config"
	"github.com/supperdoggy/SmartHomeServer/assistant-bot/pkg/handler"
	"github.com/supperdoggy/SmartHomeServer/assistant-bot/pkg/health"
	"go.uber.org/zap"
	"gopkg.in/telebot.v3"
)

func main() {
	// Load configuration
	cfg, err := config.New()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize logger
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	// Create bot instance
	botInstance, err := bot.New(cfg.BotToken, logger)
	if err != nil {
		log.Fatalf("Failed to create bot: %v", err)
	}

	// Create handler with dependencies
	h := handler.New(logger, botInstance.Bot, cfg.CalendarWebhook, cfg.TranscriptionWebhook, cfg.WhiteList, cfg.BlackList)

	// Register handlers
	botInstance.Bot.Handle(telebot.OnVoice, h.HandleVoice)
	botInstance.Bot.Handle(telebot.OnAudio, h.HandleAudio)

	// Setup health check server
	healthCheck := health.New(logger)
	go func() {
		addr := ":" + cfg.HealthCheckPort
		if err := healthCheck.StartServer(addr); err != nil {
			logger.Error("Health check server failed", zap.Error(err))
		}
	}()

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle shutdown signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		<-sigChan
		logger.Info("Received shutdown signal, stopping bot gracefully...")
		healthCheck.SetReady(false)
		botInstance.Bot.Stop()
		cancel()
	}()

	logger.Info("Bot started successfully",
		zap.String("calendar_webhook", cfg.CalendarWebhook),
		zap.String("transcription_webhook", cfg.TranscriptionWebhook),
		zap.String("health_port", cfg.HealthCheckPort))

	// Start bot (blocking)
	botInstance.Bot.Start()

	// Wait for context cancellation
	<-ctx.Done()
	logger.Info("Bot stopped gracefully")
}
