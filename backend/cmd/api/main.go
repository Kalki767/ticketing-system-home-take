package main

import (
	"context"
	"log/slog"
	"os"

	"ticketing/app"
	"ticketing/config"
	"ticketing/infrastructure/database"
)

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

	return app.NewRouter(pool, cfg.JWTSecret, app.Options{RateLimit: true}).Run(":" + cfg.Port)
}
