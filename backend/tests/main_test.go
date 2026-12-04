package tests

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"ticketing/tests/testutil"
)

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	adminURL := os.Getenv("TEST_DATABASE_URL")
	if adminURL == "" {
		fmt.Fprintln(os.Stderr, "TEST_DATABASE_URL is required")
		return 1
	}
	pool, teardown, err := testutil.SetupDatabase(context.Background(), adminURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "setup test database:", err)
		return 1
	}
	defer teardown()

	testPool = pool
	return m.Run()
}
