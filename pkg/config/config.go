package config

import "github.com/kelseyhightower/envconfig"

type Config struct {
	BotToken             string   `envconfig:"BOT_TOKEN" required:"true"`
	CalendarWebhook      string   `envconfig:"WEBHOOK" required:"true"`
	TranscriptionWebhook string   `envconfig:"TRANSCRIPTION_WEBHOOK" required:"true"`
	HealthCheckPort      string   `envconfig:"HEALTH_CHECK_PORT" default:"8080"`
	WhiteList            []string `envconfig:"WHITE_LIST" required:"true"`
	BlackList            []string `envconfig:"BLACK_LIST"`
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
