package main

import (
	"context"
	"errors"
	"log"

	"api.foreverlire.pro/internal/auth/handler"
	"api.foreverlire.pro/internal/auth/repository"
	"api.foreverlire.pro/internal/auth/service"
	"api.foreverlire.pro/internal/config"
	"api.foreverlire.pro/internal/database"
	"api.foreverlire.pro/internal/httpx"
	"api.foreverlire.pro/internal/telegram"
)

func main() {
	cfg, err := config.Load()

	if err != nil {
		log.Fatalf(
			"load config: %v",
			err,
		)
	}

	ctx := context.Background()

	pool, err := database.NewPostgres(
		ctx,
		cfg.DatabaseURL,
	)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	executor := database.NewExecutor(pool)

	users := repository.NewUserRepository(executor)
	activations := repository.NewActivationRepository(executor)
	refreshTokens := repository.NewRefreshTokenRepository(executor)

	transactor := database.NewTransactor(pool)

	publicIDGenerator := service.NewPublicIDGenerator(cfg.User.PublicIdSecret)

	accessTokens := service.NewAccessTokenGenerator(cfg.User.AccessTokenSecret)
	authService := service.NewService(users, activations, refreshTokens, transactor, publicIDGenerator, accessTokens, cfg.LegacyPepper, "UZ", cfg.TelegramBot.Username)
	userService := service.NewUserService(users)

	authHandler := handler.NewAuthHandler(authService, *cfg)
	userHandler := handler.NewUserHandler(userService)

	router := NewApiV1Router(Dependencies{
		Auth:         authHandler,
		Users:        userHandler,
		AccessTokens: accessTokens,
	})

	router = httpx.CORS(
		cfg.AllowedOrigins,
		router,
	)

	telegramClient := telegram.NewClient(
		cfg.TelegramBot.Token,
	)

	telegramListener := telegram.NewListener(
		telegramClient,
		authService,
	)

	go func() {
		err := telegramListener.Run(ctx)

		if err != nil &&
			!errors.Is(err, context.Canceled) {
			log.Printf(
				"telegram listener stopped: %v",
				err,
			)
		}
	}()

	server := NewServer(":8080", router)

	log.Printf(
		"HTTP server listening on %s",
		server.Addr,
	)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
