package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	User        UserConfig
	TelegramBot TelegramBot
}

type UserConfig struct {
	PublicIdSecret    string
	AccessTokenSecret string
}
type TelegramBot struct {
	Token    string
	Username string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	publicIdSecret := os.Getenv("PUBLIC_ID_SECRET")
	if publicIdSecret == "" {
		return nil, fmt.Errorf("PUBLIC_ID_SECRET is required")
	}

	telegramBotToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	if telegramBotToken == "" {
		return nil, fmt.Errorf("TELEGRAM_BOT_TOKEN is required")
	}

	telegramBotUsername := os.Getenv("TELEGRAM_BOT_USERNAME")
	if telegramBotUsername == "" {
		return nil, fmt.Errorf("TELEGRAM_BOT_USERNAME is required")
	}

	accessTokenSecret := os.Getenv("AUTH_ACCESS_TOKEN_SECRET")
	if accessTokenSecret == "" {
		return nil, fmt.Errorf("AUTH_ACCESS_TOKEN_SECRET is required")
	}

	return &Config{
		DatabaseURL: databaseURL,
		User: UserConfig{
			PublicIdSecret:    publicIdSecret,
			AccessTokenSecret: accessTokenSecret,
		},
		TelegramBot: TelegramBot{
			Token:    telegramBotToken,
			Username: telegramBotUsername,
		},
	}, nil
}
