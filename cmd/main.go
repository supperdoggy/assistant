package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/supperdoggy/SmartHomeServer/assistant-bot/pkg/config"
	"go.uber.org/zap"
	"gopkg.in/telebot.v3"
)

func main() {
	// Load configuration
	config, err := config.New()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize logger
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	telebotClient, err := telebot.NewBot(telebot.Settings{
		Token:  config.BotToken,
		Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
	})
	if err != nil {
		log.Fatalf("Failed to create telebot client: %v, %s", err, config.BotToken)
	}

	telebotClient.Handle(telebot.OnVoice, func(c telebot.Context) error {
		logger.Info("Received audio message", zap.String("file_id", c.Message().Voice.FileID))
		// send audio via post json to webhook
		err := telebotClient.Download(&c.Message().Voice.File, fmt.Sprintf("./%s.ogg", c.Message().Voice.FileID))
		if err != nil {
			return err
		}

		rawAudion, err := os.ReadFile(fmt.Sprintf("./%s.ogg", c.Message().Voice.FileID))
		if err != nil {
			return err
		}

		// send audio data to webhook
		resp, err := http.Post(config.CalendarWebhook, "audio/ogg", bytes.NewBuffer(rawAudion))
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		var m []map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
			return err
		}

		text, ok := m[0]["text"].(string)
		if !ok {
			return fmt.Errorf("unexpected type for text field")
		}

		telebotClient.Send(c.Sender(), text)

		return nil
	})

	// telebotClient.Handle(telebot.OnAudio, func(c telebot.Context) error {
	// // Handle audio messages
	// logger.Info("Received audio message", zap.String("file_id", c.Message().Audio.FileID))

	// ext := ".mpga"       // or detect dynamically from MIME type
	// mime := "audio/mpga" // Telegram detected MIME

	// name := fmt.Sprintf("./%s%s", c.Message().Audio.FileID, ext)
	// _ = telebotClient.Download(&c.Message().Audio.File, name)

	// // name := strings.Replace(fmt.Sprintf("./%s.%s", c.Message().Audio.FileID, c.Message().Audio.FileName), " ", "_", -1)
	// logger.Info("Downloading audio file", zap.String("file_name", name))

	// // send audio via post json to webhook
	// err = telebotClient.Download(&c.Message().Audio.File, name)
	// if err != nil {
	// 	return err
	// }

	// rawAudion, err := os.ReadFile(name)
	// if err != nil {
	// 	return err
	// }

	// logger.Info("Audio MIME type", zap.String("mime_type", c.Message().Audio.MIME))
	// logger.Info("Audio File Name", zap.String("file_name", c.Message().Audio.FileName))

	// // send audio data to webhook
	// resp, err := http.Post(config.TranscriptionWebhook, mime, bytes.NewBuffer(rawAudion))
	// if err != nil {
	// 	return err
	// }
	// defer resp.Body.Close()

	// var m []map[string]any
	// if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
	// 	return err
	// }

	// text, ok := m[0]["text"].(string)
	// if !ok {
	// 	return fmt.Errorf("unexpected type for text field")
	// }

	// telebotClient.Send(c.Sender(), text)

	// return nil
	// })

	telebotClient.Handle(telebot.OnAudio, func(c telebot.Context) error {
		// Handle audio messages
		logger.Info("Received audio message", zap.String("file_id", c.Message().Audio.FileID))

		// Prioritize the actual filename extension over MIME type
		ext := ".mp3" // default fallback
		originalFilename := c.Message().Audio.FileName

		// First, try to get extension from the original filename
		if originalFilename != "" {
			parts := strings.Split(originalFilename, ".")
			if len(parts) > 1 {
				fileExt := strings.ToLower(parts[len(parts)-1])
				ext = "." + fileExt
			}
		}

		name := fmt.Sprintf("./%s%s", c.Message().Audio.FileID, ext)
		logger.Info("Downloading audio file",
			zap.String("file_name", name),
			zap.String("extension", ext),
			zap.String("original_filename", originalFilename))

		// Download the file
		err := telebotClient.Download(&c.Message().Audio.File, name)
		if err != nil {
			return err
		}
		defer os.Remove(name) // Clean up after sending

		rawAudio, err := os.ReadFile(name)
		if err != nil {
			return err
		}

		// Create multipart form data
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)

		// Use original filename or create one with proper extension
		filename := originalFilename
		if filename == "" {
			filename = fmt.Sprintf("audio%s", ext)
		}

		part, err := writer.CreateFormFile("data", filename)
		if err != nil {
			return err
		}

		_, err = part.Write(rawAudio)
		if err != nil {
			return err
		}

		err = writer.Close()
		if err != nil {
			return err
		}

		logger.Info("Sending to webhook",
			zap.String("filename", filename),
			zap.Int("file_size", len(rawAudio)),
			zap.String("content_type", writer.FormDataContentType()))

		// Send as multipart form data
		resp, err := http.Post(config.TranscriptionWebhook, writer.FormDataContentType(), body)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		// Check response status
		// if resp.StatusCode != http.StatusOK {
		// 	bodyBytes, _ := io.ReadAll(resp.Body)
		// 	logger.Error("Webhook error",
		// 		zap.Int("status", resp.StatusCode),
		// 		zap.String("response", string(bodyBytes)))
		// 	return fmt.Errorf("webhook returned status %d", resp.StatusCode)
		// }

		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		logger.Info("Successfully sent to webhook", zap.Int("status", resp.StatusCode), zap.ByteString("response", data))

		var m []map[string]any
		if err := json.Unmarshal(data, &m); err != nil {
			logger.Info("Failed to parse JSON response", zap.ByteString("response", data))
			return err
		}

		text, ok := m[0]["text"].(string)
		if !ok || len(m) == 0 {
			logger.Error("Invalid response structure", zap.Any("response", m))
			return fmt.Errorf("unexpected type for text field")
		}

		// split text with max 4096 characters
		if len(text) > 4096 {
			for i := 0; i < len(text); i += 4096 {
				end := i + 4096
				if end > len(text) {
					end = len(text)
				}
				telebotClient.Send(c.Sender(), text[i:end])
				time.Sleep(1 * time.Second) // avoid spam
			}
			return nil
		}

		return nil
	})
	// logger.Info("Starting bot", zap.String("webhook", config.Webhook))

	telebotClient.Start()
}
