package testutil

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"ticketing/app"
)

type App struct {
	Engine *gin.Engine
	Pool   *pgxpool.Pool
}

type Result struct {
	Status      int
	ContentType string
	body        []byte
	t           *testing.T
}

func NewApp(t *testing.T, pool *pgxpool.Pool) *App {
	t.Helper()
	gin.SetMode(gin.TestMode)
	gin.DefaultWriter = io.Discard
	resetTables(t, pool)
	return &App{Engine: app.NewRouter(pool, "test-secret", app.Options{}), Pool: pool}
}

func (a *App) Request(t *testing.T, method, path, token string, body any) *Result {
	t.Helper()
	var payload bytes.Buffer
	if body != nil {
		require.NoError(t, json.NewEncoder(&payload).Encode(body))
	}
	req := httptest.NewRequest(method, path, &payload)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	a.Engine.ServeHTTP(rec, req)
	return &Result{Status: rec.Code, ContentType: rec.Header().Get("Content-Type"), body: rec.Body.Bytes(), t: t}
}

func (r *Result) Bytes() []byte { return r.body }

func (r *Result) Decode(dst any) {
	r.t.Helper()
	require.NoError(r.t, json.Unmarshal(r.body, dst), string(r.body))
}

func (r *Result) ErrorCode() string {
	r.t.Helper()
	var payload struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	r.Decode(&payload)
	return payload.Error.Code
}

func resetTables(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	rows, err := pool.Query(context.Background(),
		`SELECT tablename FROM pg_tables WHERE schemaname = 'public' AND tablename NOT IN ('schema_migrations', 'platform_settings')`)
	require.NoError(t, err)
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var name string
		require.NoError(t, rows.Scan(&name))
		tables = append(tables, name)
	}
	rows.Close()
	_, err = pool.Exec(context.Background(), "TRUNCATE "+strings.Join(tables, ", ")+" RESTART IDENTITY CASCADE")
	require.NoError(t, err)
	_, err = pool.Exec(context.Background(), `UPDATE platform_settings SET fee_basis_points = 500`)
	require.NoError(t, err)
}
