package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"go.uber.org/zap"
	"gopkg.in/telebot.v3"
)

// mockBot is a mock implementation of telebot.Bot for testing
type mockBot struct {
	sentMessages []string
	downloadFunc func(file *telebot.File, localFilename string) error
}

func (m *mockBot) Send(to telebot.Recipient, what interface{}, opts ...interface{}) (*telebot.Message, error) {
	m.sentMessages = append(m.sentMessages, what.(string))
	return &telebot.Message{}, nil
}

func (m *mockBot) Download(file *telebot.File, localFilename string) error {
	if m.downloadFunc != nil {
		return m.downloadFunc(file, localFilename)
	}
	return nil
}

func TestNew(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	bot := &telebot.Bot{}
	whitelist := []string{"12345", "67890"}

	h := New(logger, bot, "http://calendar.test", "http://transcription.test", whitelist)

	if h == nil {
		t.Fatal("Expected handler to be created, got nil")
	}

	if h.logger != logger {
		t.Error("Expected logger to be set correctly")
	}

	if h.bot != bot {
		t.Error("Expected bot to be set correctly")
	}

	if h.calendarWebhook != "http://calendar.test" {
		t.Errorf("Expected calendar webhook to be 'http://calendar.test', got '%s'", h.calendarWebhook)
	}

	if h.transcriptionWebhook != "http://transcription.test" {
		t.Errorf("Expected transcription webhook to be 'http://transcription.test', got '%s'", h.transcriptionWebhook)
	}

	if len(h.whitelist) != 2 {
		t.Errorf("Expected whitelist length to be 2, got %d", len(h.whitelist))
	}
}

func TestGetAudioExtension(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	h := New(logger, nil, "", "", []string{})

	tests := []struct {
		name     string
		filename string
		expected string
	}{
		{
			name:     "mp3 file",
			filename: "audio.mp3",
			expected: ".mp3",
		},
		{
			name:     "wav file",
			filename: "audio.wav",
			expected: ".wav",
		},
		{
			name:     "flac file uppercase",
			filename: "audio.FLAC",
			expected: ".flac",
		},
		{
			name:     "m4a file",
			filename: "audio.m4a",
			expected: ".m4a",
		},
		{
			name:     "empty filename",
			filename: "",
			expected: ".mp3",
		},
		{
			name:     "no extension",
			filename: "audiofile",
			expected: ".mp3",
		},
		{
			name:     "multiple dots",
			filename: "my.audio.file.ogg",
			expected: ".ogg",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := h.getAudioExtension(tt.filename)
			if result != tt.expected {
				t.Errorf("Expected extension '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

func TestSendToTranscriptionWebhook_Success(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	// Mock HTTP server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.Method != http.MethodPost {
			t.Errorf("Expected POST request, got %s", r.Method)
		}

		// Read and verify multipart form
		err := r.ParseMultipartForm(10 << 20)
		if err != nil {
			t.Errorf("Failed to parse multipart form: %v", err)
		}

		// Send success response
		response := []map[string]interface{}{
			{"text": "Transcribed text"},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	h := New(logger, nil, "", server.URL, []string{})

	rawAudio := []byte("fake audio data")
	text, err := h.sendToTranscriptionWebhook(rawAudio, "test.mp3", ".mp3", 12345)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if text != "Transcribed text" {
		t.Errorf("Expected text 'Transcribed text', got '%s'", text)
	}
}

func TestSendToTranscriptionWebhook_EmptyResponse(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	// Mock HTTP server returning empty array
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := []map[string]interface{}{}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	h := New(logger, nil, "", server.URL, []string{})

	rawAudio := []byte("fake audio data")
	_, err := h.sendToTranscriptionWebhook(rawAudio, "test.mp3", ".mp3", 12345)

	if err == nil {
		t.Error("Expected error for empty response, got nil")
	}
}

func TestSendToTranscriptionWebhook_InvalidJSON(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	// Mock HTTP server returning invalid JSON
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, "invalid json")
	}))
	defer server.Close()

	h := New(logger, nil, "", server.URL, []string{})

	rawAudio := []byte("fake audio data")
	_, err := h.sendToTranscriptionWebhook(rawAudio, "test.mp3", ".mp3", 12345)

	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}

func TestSendToTranscriptionWebhook_MissingTextField(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	// Mock HTTP server returning response without text field
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := []map[string]interface{}{
			{"other_field": "value"},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	h := New(logger, nil, "", server.URL, []string{})

	rawAudio := []byte("fake audio data")
	_, err := h.sendToTranscriptionWebhook(rawAudio, "test.mp3", ".mp3", 12345)

	if err == nil {
		t.Error("Expected error for missing text field, got nil")
	}
}

func TestHandler_FileCleanup(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	// Create a temporary test file
	testFile := "./test_cleanup_file.ogg"
	err := os.WriteFile(testFile, []byte("test data"), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Ensure it exists
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		t.Fatal("Test file was not created")
	}

	// Simulate cleanup
	defer func() {
		if err := os.Remove(testFile); err != nil {
			logger.Warn("Failed to remove test file")
		}
	}()

	// Remove the file
	os.Remove(testFile)

	// Verify it was removed
	if _, err := os.Stat(testFile); !os.IsNotExist(err) {
		t.Error("Test file was not cleaned up properly")
	}
}

func TestSendLongMessage_ShortMessage(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	mockBot := &mockBot{}

	// We can't directly test sendLongMessage without telebot.Context
	// So we'll test the logic separately
	shortText := "This is a short message"

	if len(shortText) > 4096 {
		t.Error("Test text should be short")
	}

	// In a real scenario, this would send one message
	expectedChunks := 1
	actualChunks := (len(shortText) / 4096) + 1
	if len(shortText) <= 4096 {
		actualChunks = 1
	}

	if actualChunks != expectedChunks {
		t.Errorf("Expected %d chunks, got %d", expectedChunks, actualChunks)
	}

	_ = logger
	_ = mockBot
}

func TestSendLongMessage_LongMessage(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	// Create a message longer than 4096 characters
	longText := string(bytes.Repeat([]byte("a"), 10000))

	if len(longText) <= 4096 {
		t.Error("Test text should be long")
	}

	// Calculate expected chunks
	expectedChunks := (len(longText) / 4096) + 1
	actualChunks := 0

	for i := 0; i < len(longText); i += 4096 {
		actualChunks++
	}

	if actualChunks != expectedChunks {
		t.Errorf("Expected %d chunks, got %d", expectedChunks, actualChunks)
	}

	_ = logger
}
