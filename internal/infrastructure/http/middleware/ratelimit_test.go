package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestRateLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(RateLimit(2))
	r.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	for i := 0; i < 2; i++ {
		w := requestWithKey(r, "dev-key")
		if w.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
		}
	}

	w := requestWithKey(r, "dev-key")
	assertErrorCode(t, w, http.StatusTooManyRequests, "rate_limited")

	other := requestWithKey(r, "other-key")
	if other.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, other.Code)
	}
}

func TestRateLimiterWindowReset(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	limiter := newRateLimiter(1, time.Minute, func() time.Time {
		return now
	})

	if !limiter.allow("dev-key") {
		t.Fatal("expected first request to be allowed")
	}
	if limiter.allow("dev-key") {
		t.Fatal("expected second request to be blocked")
	}

	now = now.Add(time.Minute)
	if !limiter.allow("dev-key") {
		t.Fatal("expected request to be allowed after window reset")
	}
}

func requestWithKey(r http.Handler, key string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set(apiKeyHeader, key)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}
