package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/application/port"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/infrastructure/http/response"
)

type rateLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	now     func() time.Time
	entries map[string]*rateLimitEntry
}

type rateLimitEntry struct {
	start time.Time
	count int
}

func RateLimit(limit int, metrics port.Metrics) gin.HandlerFunc {
	limiter := newRateLimiter(limit, time.Minute, time.Now)

	return func(c *gin.Context) {
		key := c.GetHeader(apiKeyHeader)
		if !limiter.allow(key) {
			metrics.RateLimited()
			response.WriteError(c, http.StatusTooManyRequests, "rate_limited", "rate limit exceeded")
			c.Abort()
			return
		}

		c.Next()
	}
}

func newRateLimiter(limit int, window time.Duration, now func() time.Time) *rateLimiter {
	return &rateLimiter{
		limit:   limit,
		window:  window,
		now:     now,
		entries: make(map[string]*rateLimitEntry),
	}
}

func (l *rateLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	entry, ok := l.entries[key]
	if !ok || now.Sub(entry.start) >= l.window {
		l.entries[key] = &rateLimitEntry{start: now, count: 1}
		return true
	}

	if entry.count >= l.limit {
		return false
	}

	entry.count++
	return true
}
