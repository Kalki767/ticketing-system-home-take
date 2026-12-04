package middleware

import (
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"ticketing/delivery/response"
)

type window struct {
	start time.Time
	count int
}

type rateLimiter struct {
	mu      sync.Mutex
	limit   int
	period  time.Duration
	clients map[string]*window
}

// RateLimit allows at most limit requests per client IP in each period (fixed window).
func RateLimit(limit int, period time.Duration) gin.HandlerFunc {
	l := &rateLimiter{limit: limit, period: period, clients: make(map[string]*window)}
	return func(c *gin.Context) {
		if retryAfter, ok := l.allow(c.ClientIP(), time.Now()); !ok {
			c.Header("Retry-After", strconv.Itoa(int(retryAfter.Seconds())+1))
			response.RateLimited(c)
			return
		}
		c.Next()
	}
}

func (l *rateLimiter) allow(client string, now time.Time) (time.Duration, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.evictExpired(now)
	w, found := l.clients[client]
	if !found || now.Sub(w.start) >= l.period {
		w = &window{start: now}
		l.clients[client] = w
	}
	if w.count >= l.limit {
		return w.start.Add(l.period).Sub(now), false
	}
	w.count++
	return 0, true
}

func (l *rateLimiter) evictExpired(now time.Time) {
	if len(l.clients) < 1024 {
		return
	}
	for client, w := range l.clients {
		if now.Sub(w.start) >= l.period {
			delete(l.clients, client)
		}
	}
}
