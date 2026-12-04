package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"

	"ticketing/app"
	"ticketing/application/auth"
	"ticketing/config"
	"ticketing/infrastructure/database"
)

func main() {
	email := flag.String("email", "", "administrator email")
	password := flag.String("password", "", "administrator password (min 8 characters)")
	name := flag.String("name", "Administrator", "administrator full name")
	flag.Parse()

	if err := run(*email, *password, *name); err != nil {
		slog.Error("create admin", "err", err)
		os.Exit(1)
	}
	fmt.Println("administrator created:", *email)
}

func run(email, password, name string) error {
	if email == "" || len(password) < 8 {
		return fmt.Errorf("-email and a -password of at least 8 characters are required")
	}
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

	return app.CreateAdmin(ctx, pool, cfg.JWTSecret, auth.RegisterInput{Email: email, Password: password, FullName: name})
}
