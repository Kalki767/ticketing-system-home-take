package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"ticketing/application/auth"
	"ticketing/config"
	"ticketing/delivery/handler"
	"ticketing/delivery/router"
	"ticketing/infrastructure/database"
	"ticketing/infrastructure/repository"
	"ticketing/infrastructure/security"
)

const tokenTTL = 24 * time.Hour

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := database.Migrate(cfg.DatabaseURL); err != nil {
		return err
	}
	pool, err := database.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	tokens := security.NewTokenService(cfg.JWTSecret, tokenTTL)
	authService := auth.NewService(repository.NewUserRepository(pool), security.PasswordHasher{}, tokens)

	engine := router.New(router.Deps{
		Verifier: tokens,
		Auth:     handler.NewAuthHandler(authService),
	})
	return engine.Run(":" + cfg.Port)
}
