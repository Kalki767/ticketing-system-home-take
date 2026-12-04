package testutil

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/url"

	"github.com/jackc/pgx/v5/pgxpool"

	"ticketing/infrastructure/database"
)

// SetupDatabase creates a throwaway migrated database and returns a pool to it.
func SetupDatabase(ctx context.Context, adminURL string) (*pgxpool.Pool, func(), error) {
	admin, err := database.Connect(ctx, adminURL)
	if err != nil {
		return nil, nil, err
	}
	suffix := make([]byte, 4)
	if _, err := rand.Read(suffix); err != nil {
		return nil, nil, err
	}
	name := "ticketing_test_" + hex.EncodeToString(suffix)
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		return nil, nil, fmt.Errorf("create test database: %w", err)
	}

	testURL, err := withDatabase(adminURL, name)
	if err != nil {
		return nil, nil, err
	}
	if err := database.Migrate(testURL); err != nil {
		return nil, nil, err
	}
	pool, err := database.Connect(ctx, testURL)
	if err != nil {
		return nil, nil, err
	}

	teardown := func() {
		pool.Close()
		_, _ = admin.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)")
		admin.Close()
	}
	return pool, teardown, nil
}

func withDatabase(rawURL, name string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	u.Path = "/" + name
	return u.String(), nil
}
