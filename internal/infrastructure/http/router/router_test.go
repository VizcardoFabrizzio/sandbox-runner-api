package router

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"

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

func testRouter(executor handler.Executor, rateLimit int, maxConcurrency int) *gin.Engine {
	return New(Dependencies{
		DB:                 fakePinger{},
		Executor:           executor,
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
