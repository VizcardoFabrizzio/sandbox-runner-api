package middleware

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestConcurrencyLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	started := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once

	r := gin.New()
	metrics := &fakeMetrics{}
	r.Use(ConcurrencyLimit(1, metrics))
	r.GET("/test", func(c *gin.Context) {
		once.Do(func() {
			close(started)
		})
		<-release
		c.Status(http.StatusOK)
	})

	first := httptest.NewRecorder()
	firstDone := make(chan struct{})
	go func() {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		r.ServeHTTP(first, req)
		close(firstDone)
	}()

	<-started

	second := httptest.NewRecorder()
	r.ServeHTTP(second, httptest.NewRequest(http.MethodGet, "/test", nil))
	assertErrorCode(t, second, http.StatusTooManyRequests, "too_many_requests")
	if metrics.concurrencyRejected != 1 {
		t.Fatalf("expected concurrency rejected metric 1, got %d", metrics.concurrencyRejected)
	}

	close(release)
	<-firstDone

	if first.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, first.Code)
	}

	third := httptest.NewRecorder()
	r.ServeHTTP(third, httptest.NewRequest(http.MethodGet, "/test", nil))
	if third.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, third.Code)
	}
}
