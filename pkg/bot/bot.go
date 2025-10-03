package bot

import (
	"time"

	"go.uber.org/zap"
	"gopkg.in/telebot.v3"
)

type Bot struct {
	Bot *telebot.Bot
	Log *zap.Logger
}

// New creates a new Bot instance with long polling configured.
func New(botToken string, log *zap.Logger) (*Bot, error) {
	telebotClient, err := telebot.NewBot(telebot.Settings{
		Token:  botToken,
		Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
	})
	if err != nil {
		return nil, err
	}
	return &Bot{
		Bot: telebotClient,
		Log: log,
	}, nil
}
