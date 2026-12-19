package router

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/infrastructure/http/handler"
)

func testRouterWithLogger(executor handler.Executor, log *slog.Logger) *gin.Engine {
	return testRouterWithDeps(executor, &fakeHistoryGetter{}, log, 10, 2)
}

func TestRequestIDHeaderAndRequestLog(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))
	r := testRouterWithLogger(fakeExecutor{}, log)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.Header.Set("X-Request-ID", "client-request-123")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}
	if got := w.Header().Get("X-Request-ID"); got != "client-request-123" {
		t.Fatalf("expected request id %q, got %q", "client-request-123", got)
	}

	var record map[string]any
	if err := json.Unmarshal(buf.Bytes(), &record); err != nil {
		t.Fatalf("unmarshal log: %v", err)
	}
	if record["msg"] != "request completed" {
		t.Fatalf("expected log msg %q, got %v", "request completed", record["msg"])
	}
	if record["request_id"] != "client-request-123" {
		t.Fatalf("expected log request_id %q, got %v", "client-request-123", record["request_id"])
	}
}

func TestRequestIDGeneratedOnError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := testRouter(fakeExecutor{}, 10, 2)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/languages", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assertErrorCode(t, w, http.StatusUnauthorized, "unauthorized")

	id := w.Header().Get("X-Request-ID")
	if id == "" {
		t.Fatal("expected X-Request-ID header to be set")
	}
	if _, err := uuid.Parse(id); err != nil {
		t.Fatalf("expected generated UUID, got %q: %v", id, err)
	}
}
