package router

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/application/usecase"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/infrastructure/http/handler"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/infrastructure/http/response"
)

type fakePinger struct{}

func (fakePinger) PingContext(context.Context) error {
	return nil
}

type fakeExecutor struct{}

func (fakeExecutor) Execute(context.Context, usecase.ExecuteSnippetInput) (entity.Result, error) {
	return entity.Result{
		ID:     "exec-1",
		Status: entity.StatusCompleted,
	}, nil
}

type blockingExecutor struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func (b *blockingExecutor) Execute(context.Context, usecase.ExecuteSnippetInput) (entity.Result, error) {
	b.once.Do(func() {
		close(b.started)
	})
	<-b.release
	return entity.Result{
		ID:     "exec-1",
		Status: entity.StatusCompleted,
	}, nil
}

type fakeHistoryGetter struct {
	execution entity.Execution
	err       error
	id        string
}

func (f *fakeHistoryGetter) Execute(_ context.Context, id string) (entity.Execution, error) {
	f.id = id
	return f.execution, f.err
}

func testRouter(executor handler.Executor, rateLimit int, maxConcurrency int) *gin.Engine {
	return testRouterWithHistory(executor, &fakeHistoryGetter{}, rateLimit, maxConcurrency)
}

func testRouterWithHistory(executor handler.Executor, history handler.ExecutionGetter, rateLimit int, maxConcurrency int) *gin.Engine {
	return testRouterWithDeps(executor, history, nil, rateLimit, maxConcurrency)
}

func testRouterWithLogger(executor handler.Executor, log *slog.Logger) *gin.Engine {
	return testRouterWithDeps(executor, &fakeHistoryGetter{}, log, 10, 2)
}

func testRouterWithDeps(executor handler.Executor, history handler.ExecutionGetter, log *slog.Logger, rateLimit int, maxConcurrency int) *gin.Engine {
	return New(Dependencies{
		Log:                log,
		DB:                 fakePinger{},
		Executor:           executor,
		History:            history,
		MaxBodyBytes:       131072,
		DefaultTimeoutMS:   5000,
		APIKey:             "dev-key",
		RateLimitPerMinute: rateLimit,
		MaxConcurrency:     maxConcurrency,
	})
}

func TestAPIKeyProtectsAPIRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := testRouter(fakeExecutor{}, 10, 2)

	tests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{name: "executions", method: http.MethodPost, path: "/api/v1/executions", body: `{"language":"python","code":"print(1)"}`},
		{name: "execution history", method: http.MethodGet, path: "/api/v1/executions/exec-1"},
		{name: "languages", method: http.MethodGet, path: "/api/v1/languages"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assertErrorCode(t, w, http.StatusUnauthorized, "unauthorized")
		})
	}
}

func TestPublicRoutesDoNotRequireAPIKey(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := testRouter(fakeExecutor{}, 10, 2)

	for _, path := range []string{"/health", "/ready"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("GET %s: expected status %d, got %d", path, http.StatusOK, w.Code)
		}
	}
}

func TestAPIKeyAllowsValidKey(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := testRouter(fakeExecutor{}, 10, 2)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/languages", nil)
	req.Header.Set("X-API-Key", "dev-key")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestExecutionHistoryThroughRouter(t *testing.T) {
	gin.SetMode(gin.TestMode)

	history := &fakeHistoryGetter{
		execution: entity.Execution{
			ID:        "exec-1",
			Language:  entity.LanguagePython,
			Status:    entity.StatusCompleted,
			CreatedAt: time.Date(2026, 12, 18, 10, 30, 0, 0, time.UTC),
		},
	}
	r := testRouterWithHistory(fakeExecutor{}, history, 10, 2)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/executions/exec-1", nil)
	req.Header.Set("X-API-Key", "dev-key")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}
	if history.id != "exec-1" {
		t.Fatalf("expected id %q, got %q", "exec-1", history.id)
	}

	notFound := &fakeHistoryGetter{err: entity.ErrExecutionNotFound}
	r = testRouterWithHistory(fakeExecutor{}, notFound, 10, 2)

	req = httptest.NewRequest(http.MethodGet, "/api/v1/executions/missing", nil)
	req.Header.Set("X-API-Key", "dev-key")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assertErrorCode(t, w, http.StatusNotFound, "execution_not_found")
}

func TestRateLimitThroughRouter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := testRouter(fakeExecutor{}, 2, 2)

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/languages", nil)
		req.Header.Set("X-API-Key", "dev-key")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/languages", nil)
	req.Header.Set("X-API-Key", "dev-key")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assertErrorCode(t, w, http.StatusTooManyRequests, "rate_limited")
}

func TestConcurrencyLimitThroughRouter(t *testing.T) {
	gin.SetMode(gin.TestMode)

	executor := &blockingExecutor{
		started: make(chan struct{}),
		release: make(chan struct{}),
	}
	r := testRouter(executor, 10, 1)

	first := httptest.NewRecorder()
	firstDone := make(chan struct{})
	go func() {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/executions", strings.NewReader(`{"language":"python","code":"print(1)"}`))
		req.Header.Set("X-API-Key", "dev-key")
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(first, req)
		close(firstDone)
	}()

	<-executor.started

	second := httptest.NewRequest(http.MethodPost, "/api/v1/executions", strings.NewReader(`{"language":"python","code":"print(1)"}`))
	second.Header.Set("X-API-Key", "dev-key")
	second.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, second)

	assertErrorCode(t, w, http.StatusTooManyRequests, "too_many_requests")

	close(executor.release)
	<-firstDone

	if first.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, first.Code)
	}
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

func assertErrorCode(t *testing.T, w *httptest.ResponseRecorder, expectedStatus int, expectedCode string) {
	t.Helper()

	if w.Code != expectedStatus {
		t.Fatalf("expected status %d, got %d", expectedStatus, w.Code)
	}

	var res response.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if res.Error.Code != expectedCode {
		t.Fatalf("expected error code %q, got %q", expectedCode, res.Error.Code)
	}
}
