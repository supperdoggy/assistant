package config

import "github.com/kelseyhightower/envconfig"

type Config struct {
	BotToken             string `envconfig:"BOT_TOKEN"`
	CalendarWebhook      string `envconfig:"WEBHOOK"`
	TranscriptionWebhook string `envconfig:"TRANSCRIPTION_WEBHOOK"`
}

// New creates a new Config instance and populates it with values from environment variables.
func New() (*Config, error) {
	cfg := new(Config)
	err := envconfig.Process("", cfg)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}
