package main

import (
	"context"
	"log/slog"
	"os"

	"ticketing/config"
	"ticketing/delivery/router"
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

	return router.New().Run(":" + cfg.Port)
}
