package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"

	"ticketing/app"
	"ticketing/application/auth"
	"ticketing/config"
	"ticketing/infrastructure/database"
)

const demoPassword = "Password123!"

func main() {
	if err := run(); err != nil {
		slog.Error("seed", "err", err)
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
	ctx := context.Background()
	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	var events int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM events`).Scan(&events); err != nil {
		return err
	}
	if events > 0 {
		fmt.Println("demo data already loaded, nothing to do")
		return nil
	}

	adminIn := auth.RegisterInput{Email: "admin@example.com", Password: demoPassword, FullName: "Platform Admin"}
	if err := app.CreateAdmin(ctx, pool, cfg.JWTSecret, adminIn); err != nil && !isDuplicate(err) {
		return err
	}

	gin.SetMode(gin.ReleaseMode)
	gin.DefaultWriter = io.Discard
	a := &api{engine: app.NewRouter(pool, cfg.JWTSecret, app.Options{})}
	loadDemoData(a)
	if a.err != nil {
		return a.err
	}
	fmt.Println("demo data loaded; every account uses the password", demoPassword)
	return nil
}

func isDuplicate(err error) bool {
	return err != nil && err.Error() == "email is already registered"
}
