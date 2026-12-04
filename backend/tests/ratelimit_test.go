package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ticketing/delivery/middleware"
)

func limitedEngine(limit int, period time.Duration) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.RateLimit(limit, period))
	r.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })
	return r
}

func ping(r *gin.Engine, remoteAddr string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.RemoteAddr = remoteAddr
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestRateLimitRejectsRequestsOverTheLimit(t *testing.T) {
	r := limitedEngine(3, time.Hour)

	for range 3 {
		require.Equal(t, http.StatusOK, ping(r, "203.0.113.1:1000").Code)
	}
	rec := ping(r, "203.0.113.1:1000")

	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.NotEmpty(t, rec.Header().Get("Retry-After"))
	assert.Contains(t, rec.Body.String(), `"code":"rate_limited"`)
}

func TestRateLimitIsPerClient(t *testing.T) {
	r := limitedEngine(1, time.Hour)

	require.Equal(t, http.StatusOK, ping(r, "203.0.113.1:1000").Code)
	assert.Equal(t, http.StatusTooManyRequests, ping(r, "203.0.113.1:1001").Code)
	assert.Equal(t, http.StatusOK, ping(r, "203.0.113.2:1000").Code)
}

func TestRateLimitResetsAfterTheWindow(t *testing.T) {
	r := limitedEngine(1, 50*time.Millisecond)

	require.Equal(t, http.StatusOK, ping(r, "203.0.113.1:1000").Code)
	require.Equal(t, http.StatusTooManyRequests, ping(r, "203.0.113.1:1000").Code)
	time.Sleep(70 * time.Millisecond)

	assert.Equal(t, http.StatusOK, ping(r, "203.0.113.1:1000").Code)
}
