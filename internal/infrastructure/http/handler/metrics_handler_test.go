package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestMetricsHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	metrics := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("sandbox_executions_total 1\n"))
	})

	r := gin.New()
	h := NewMetricsHandler(metrics)
	r.GET("/metrics", h.Metrics)

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}
	if w.Body.String() != "sandbox_executions_total 1\n" {
		t.Fatalf("unexpected body %q", w.Body.String())
	}
}
