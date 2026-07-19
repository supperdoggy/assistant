package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"go.uber.org/zap"
	"gopkg.in/telebot.v3"
)

type Handler struct {
	logger               *zap.Logger
	bot                  *telebot.Bot
	calendarWebhook      string
	transcriptionWebhook string
	whitelist            []string
	blacklist            []string
}

func New(logger *zap.Logger, bot *telebot.Bot, calendarWebhook, transcriptionWebhook string, whitelist, blacklist []string) *Handler {
	return &Handler{
		logger:               logger,
		bot:                  bot,
		calendarWebhook:      calendarWebhook,
		transcriptionWebhook: transcriptionWebhook,
		whitelist:            whitelist,
		blacklist:            blacklist,
	}
}

// HandleVoice processes voice messages from Telegram
func (h *Handler) HandleVoice(c telebot.Context) error {
	userIDStr := fmt.Sprint(c.Sender().ID)

	if slices.Contains(h.blacklist, userIDStr) {
		return fmt.Errorf("user %d is blacklisted", c.Sender().ID)
	}

	if !slices.Contains(h.whitelist, userIDStr) {
		return fmt.Errorf("user %d is not whitelisted", c.Sender().ID)
	}

	userID := c.Sender().ID
	fileID := c.Message().Voice.FileID

	h.logger.Info("Received voice message",
		zap.Int64("user_id", userID),
		zap.String("file_id", fileID))

	filename := fmt.Sprintf("./%s.ogg", fileID)

	// Download voice file
	if err := h.bot.Download(&c.Message().Voice.File, filename); err != nil {
		h.logger.Error("Failed to download voice file",
			zap.Error(err),
			zap.Int64("user_id", userID),
			zap.String("file_id", fileID))
		_, _ = h.bot.Send(c.Sender(), "Sorry, failed to download voice message. Please try again.")
		return err
	}
	defer func() {
		if err := os.Remove(filename); err != nil {
			h.logger.Warn("Failed to remove voice file",
				zap.Error(err),
				zap.String("filename", filename))
		}
	}()

	// Read audio data
	rawAudio, err := os.ReadFile(filename)
	if err != nil {
		h.logger.Error("Failed to read voice file",
			zap.Error(err),
			zap.Int64("user_id", userID))
		_, _ = h.bot.Send(c.Sender(), "Sorry, failed to process voice message. Please try again.")
		return err
	}

	// Send audio to webhook
	resp, err := http.Post(h.calendarWebhook, "audio/ogg", bytes.NewBuffer(rawAudio))
	if err != nil {
		h.logger.Error("Failed to send to webhook",
			zap.Error(err),
			zap.Int64("user_id", userID),
			zap.String("webhook", h.calendarWebhook))
		_, _ = h.bot.Send(c.Sender(), "Sorry, transcription service is unavailable. Please try again later.")
		return err
	}
	defer resp.Body.Close()

	// Parse response
	var result []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		h.logger.Error("Failed to decode response",
			zap.Error(err),
			zap.Int("status_code", resp.StatusCode),
			zap.Int64("user_id", userID))
		_, _ = h.bot.Send(c.Sender(), "Sorry, failed to process transcription response. Please try again.")
		return err
	}

	if len(result) == 0 {
		h.logger.Error("Empty response from webhook",
			zap.Int64("user_id", userID))
		_, _ = h.bot.Send(c.Sender(), "Sorry, received empty response from transcription service.")
		return fmt.Errorf("empty response from webhook")
	}

	text, ok := result[0]["text"].(string)
	if !ok {
		h.logger.Error("Invalid text field in response",
			zap.Int64("user_id", userID),
			zap.Any("result", result[0]))
		_, _ = h.bot.Send(c.Sender(), "Sorry, received invalid response from transcription service.")
		return fmt.Errorf("unexpected type for text field")
	}

	h.logger.Info("Voice message processed successfully",
		zap.Int64("user_id", userID),
		zap.Int("text_length", len(text)))

	// Send response to user
	if _, err := h.bot.Send(c.Sender(), text); err != nil {
		h.logger.Error("Failed to send response to user",
			zap.Error(err),
			zap.Int64("user_id", userID))
		return err
	}

	return nil
}

// HandleAudio processes audio messages from Telegram
func (h *Handler) HandleAudio(c telebot.Context) error {
	userIDStr := fmt.Sprint(c.Sender().ID)

	if slices.Contains(h.blacklist, userIDStr) {
		return fmt.Errorf("user %d is blacklisted", c.Sender().ID)
	}

	if !slices.Contains(h.whitelist, userIDStr) {
		return fmt.Errorf("user %d is not whitelisted", c.Sender().ID)
	}

	userID := c.Sender().ID
	fileID := c.Message().Audio.FileID

	h.logger.Info("Received audio message",
		zap.Int64("user_id", userID),
		zap.String("file_id", fileID))

	// Determine file extension
	ext := h.getAudioExtension(c.Message().Audio.FileName)
	filename := fmt.Sprintf("./%s%s", fileID, ext)

	h.logger.Info("Downloading audio file",
		zap.String("file_name", filename),
		zap.String("extension", ext),
		zap.String("original_filename", c.Message().Audio.FileName),
		zap.Int64("user_id", userID))

	// Download audio file
	if err := h.bot.Download(&c.Message().Audio.File, filename); err != nil {
		h.logger.Error("Failed to download audio file",
			zap.Error(err),
			zap.Int64("user_id", userID),
			zap.String("file_id", fileID))
		_, _ = h.bot.Send(c.Sender(), "Sorry, failed to download audio file. Please try again.")
		return err
	}
	defer func() {
		if err := os.Remove(filename); err != nil {
			h.logger.Warn("Failed to remove audio file",
				zap.Error(err),
				zap.String("filename", filename))
		}
	}()

	// Read audio data
	rawAudio, err := os.ReadFile(filename)
	if err != nil {
		h.logger.Error("Failed to read audio file",
			zap.Error(err),
			zap.Int64("user_id", userID))
		_, _ = h.bot.Send(c.Sender(), "Sorry, failed to process audio file. Please try again.")
		return err
	}

	// Send to transcription webhook
	text, err := h.sendToTranscriptionWebhook(rawAudio, c.Message().Audio.FileName, ext, userID)
	if err != nil {
		h.logger.Error("Failed to transcribe audio",
			zap.Error(err),
			zap.Int64("user_id", userID))
		_, _ = h.bot.Send(c.Sender(), "Sorry, transcription failed. Please try again later.")
		return err
	}

	h.logger.Info("Audio message processed successfully",
		zap.Int64("user_id", userID),
		zap.Int("text_length", len(text)))

	// Send response to user (split if needed)
	return h.sendLongMessage(c, text, userID)
}

// getAudioExtension determines the file extension from the filename
func (h *Handler) getAudioExtension(originalFilename string) string {
	if originalFilename == "" {
		return ".mp3"
	}

	parts := strings.Split(originalFilename, ".")
	if len(parts) > 1 {
		fileExt := strings.ToLower(parts[len(parts)-1])
		return "." + fileExt
	}

	return ".mp3"
}

// sendToTranscriptionWebhook sends audio data to the transcription webhook
func (h *Handler) sendToTranscriptionWebhook(rawAudio []byte, originalFilename, ext string, userID int64) (string, error) {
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
		return "", err
	}

	if _, err := part.Write(rawAudio); err != nil {
		return "", err
	}

	if err := writer.Close(); err != nil {
		return "", err
	}

	h.logger.Info("Sending to webhook",
		zap.String("filename", filename),
		zap.Int("file_size", len(rawAudio)),
		zap.String("content_type", writer.FormDataContentType()),
		zap.Int64("user_id", userID))

	// Send as multipart form data
	resp, err := http.Post(h.transcriptionWebhook, writer.FormDataContentType(), body)
	if err != nil {
		h.logger.Error("Failed to POST to transcription webhook",
			zap.Error(err),
			zap.String("webhook", h.transcriptionWebhook),
			zap.Int64("user_id", userID))
		return "", err
	}
	defer resp.Body.Close()

	// Read response
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		h.logger.Error("Failed to read webhook response",
			zap.Error(err),
			zap.Int64("user_id", userID))
		return "", err
	}

	h.logger.Info("Successfully sent to webhook",
		zap.Int("status", resp.StatusCode),
		zap.ByteString("response", data),
		zap.Int64("user_id", userID))

	// Parse response
	var result []map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		h.logger.Error("Failed to parse JSON response",
			zap.ByteString("response", data),
			zap.Error(err),
			zap.Int64("user_id", userID))
		return "", err
	}

	if len(result) == 0 {
		h.logger.Error("Empty response structure",
			zap.Any("response", result),
			zap.Int64("user_id", userID))
		return "", fmt.Errorf("empty response from webhook")
	}

	text, ok := result[0]["text"].(string)
	if !ok {
		h.logger.Error("Invalid response structure",
			zap.Any("response", result),
			zap.Int64("user_id", userID))
		return "", fmt.Errorf("unexpected type for text field")
	}

	return text, nil
}

// sendLongMessage splits long messages to comply with Telegram's 4096 character limit
func (h *Handler) sendLongMessage(c telebot.Context, text string, userID int64) error {
	const maxLength = 4096

	if len(text) <= maxLength {
		if _, err := h.bot.Send(c.Sender(), text); err != nil {
			h.logger.Error("Failed to send message to user",
				zap.Error(err),
				zap.Int64("user_id", userID))
			return err
		}
		return nil
	}

	h.logger.Info("Splitting long message",
		zap.Int("text_length", len(text)),
		zap.Int("chunks", (len(text)/maxLength)+1),
		zap.Int64("user_id", userID))

	// Split message into chunks
	for i := 0; i < len(text); i += maxLength {
		end := i + maxLength
		if end > len(text) {
			end = len(text)
		}

		if _, err := h.bot.Send(c.Sender(), text[i:end]); err != nil {
			h.logger.Error("Failed to send message chunk",
				zap.Error(err),
				zap.Int("chunk_index", i/maxLength),
				zap.Int64("user_id", userID))
			return err
		}

		time.Sleep(1 * time.Second) // Avoid spam
	}

	return nil
}
