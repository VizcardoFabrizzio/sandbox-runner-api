package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRequestLogger(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))

	r := gin.New()
	r.Use(RequestID())
	r.Use(RequestLogger(log))
	r.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusCreated)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Request-ID", "req-log-1")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var record map[string]any
	if err := json.Unmarshal(buf.Bytes(), &record); err != nil {
		t.Fatalf("unmarshal log: %v", err)
	}
	if record["msg"] != "request completed" {
		t.Fatalf("expected msg %q, got %v", "request completed", record["msg"])
	}
	if record["request_id"] != "req-log-1" {
		t.Fatalf("expected request_id %q, got %v", "req-log-1", record["request_id"])
	}
	if record["method"] != "GET" {
		t.Fatalf("expected method %q, got %v", "GET", record["method"])
	}
	if record["path"] != "/test" {
		t.Fatalf("expected path %q, got %v", "/test", record["path"])
	}
	status, ok := record["status"].(float64)
	if !ok || status != float64(http.StatusCreated) {
		t.Fatalf("expected status %d, got %v", http.StatusCreated, record["status"])
	}
	if _, ok := record["duration_ms"].(float64); !ok {
		t.Fatalf("expected duration_ms, got %v", record["duration_ms"])
	}
}
