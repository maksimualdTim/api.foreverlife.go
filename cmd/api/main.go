package main

import (
	"context"
	"errors"
	"log"

	authHandlerPkg "api.foreverlire.pro/internal/auth/handler"
	authRepositoryPkg "api.foreverlire.pro/internal/auth/repository"
	authServicePkg "api.foreverlire.pro/internal/auth/service"
	"api.foreverlire.pro/internal/config"
	"api.foreverlire.pro/internal/database"
	"api.foreverlire.pro/internal/httpx"
	"api.foreverlire.pro/internal/telegram"
	treeHandlerPkg "api.foreverlire.pro/internal/tree/handler"
	treeRepositoryPkg "api.foreverlire.pro/internal/tree/repository"
	treeServicePkg "api.foreverlire.pro/internal/tree/service"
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

	users := authRepositoryPkg.NewUserRepository(executor)
	activations := authRepositoryPkg.NewActivationRepository(executor)
	refreshTokens := authRepositoryPkg.NewRefreshTokenRepository(executor)
	treeRepository := treeRepositoryPkg.NewTreeRepository(executor)

	transactor := database.NewTransactor(pool)

	publicIDGenerator := authServicePkg.NewPublicIDGenerator(cfg.User.PublicIdSecret)

	accessTokens := authServicePkg.NewAccessTokenGenerator(cfg.User.AccessTokenSecret)
	authService := authServicePkg.NewService(users, activations, refreshTokens, transactor, publicIDGenerator, accessTokens, cfg.LegacyPepper, "UZ", cfg.TelegramBot.Username)
	userService := authServicePkg.NewUserService(users)
	treeService := treeServicePkg.NewTreeService(treeRepository)
	statusService := treeServicePkg.NewStatusService(treeRepository)

	authHandler := authHandlerPkg.NewAuthHandler(authService, *cfg)
	userHandler := authHandlerPkg.NewUserHandler(userService)
	treeHandler := treeHandlerPkg.NewTreeHandler(treeService)
	statushandler := treeHandlerPkg.NewStatusHandler(statusService)

	router := NewApiV1Router(Dependencies{
		Auth:         authHandler,
		Users:        userHandler,
		Tree:         treeHandler,
		Status:       statushandler,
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
