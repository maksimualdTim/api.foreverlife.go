package config

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type CookieConfig struct {
	Secure   bool
	SameSite http.SameSite
	Domain   string
}
type Config struct {
	DatabaseURL    string
	User           UserConfig
	TelegramBot    TelegramBot
	AllowedOrigins []string
	Cookie         CookieConfig
	LegacyPepper   string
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

	secure, err := strconv.ParseBool(os.Getenv("COOKIE_SECURE"))
	if err != nil {
		return nil, fmt.Errorf("COOKIE_SECURE is not bool")
	}

	pepper := os.Getenv("UCMS_PEPPER")

	if pepper == "" {
		return nil, fmt.Errorf("UCMS_PEPPER is required")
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
		AllowedOrigins: parseCSV(
			os.Getenv("CORS_ALLOWED_ORIGINS"),
		),
		Cookie: CookieConfig{
			Secure:   secure,
			SameSite: http.SameSiteLaxMode,
			Domain:   os.Getenv("FRONTEND_DOMAIN"),
		},
		LegacyPepper: pepper,
	}, nil
}

func parseCSV(
	value string,
) []string {
	var result []string

	for _, item := range strings.Split(
		value,
		",",
	) {
		item = strings.TrimSpace(item)

		if item != "" {
			result = append(
				result,
				item,
			)
		}
	}

	return result
}
