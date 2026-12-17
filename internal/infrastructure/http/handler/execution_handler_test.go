package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/application/usecase"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/infrastructure/http/response"
)

type fakeExecutor struct {
	result entity.Result
	err    error
	input  usecase.ExecuteSnippetInput
}

func (f *fakeExecutor) Execute(_ context.Context, input usecase.ExecuteSnippetInput) (entity.Result, error) {
	f.input = input
	return f.result, f.err
}

func TestExecuteSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)

	executor := &fakeExecutor{
		result: entity.Result{
			ID:         "exec-1",
			Status:     entity.StatusCompleted,
			Stdout:     "hello\n",
			Stderr:     "",
			ExitCode:   0,
			DurationMS: 10,
			CPUUserMS:  2,
			CPUSysMS:   1,
			MaxRSSKB:   1024,
			TimedOut:   false,
			Truncated:  false,
		},
	}
	h := NewExecutionHandler(executor, 1024)

	r := gin.New()
	r.POST("/api/v1/executions", h.Execute)

	body := `{"language":"python","code":"print('hello')","timeout_ms":1000,"memory_mb":64}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/executions", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var res executeResponse
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if res.ID != "exec-1" {
		t.Fatalf("expected id exec-1, got %q", res.ID)
	}
	if res.Status != "completed" {
		t.Fatalf("expected status completed, got %q", res.Status)
	}
	if res.Stdout != "hello\n" {
		t.Fatalf("expected stdout hello, got %q", res.Stdout)
	}
	if executor.input.Language != "python" {
		t.Fatalf("expected language python, got %q", executor.input.Language)
	}
}

func TestExecuteTimeout(t *testing.T) {
	gin.SetMode(gin.TestMode)

	executor := &fakeExecutor{
		result: entity.Result{
			ID:         "exec-timeout",
			Status:     entity.StatusTimeout,
			ExitCode:   -1,
			DurationMS: 3001,
			TimedOut:   true,
		},
	}
	h := NewExecutionHandler(executor, 1024)

	r := gin.New()
	r.POST("/api/v1/executions", h.Execute)

	body := `{"language":"python","code":"while True: pass","timeout_ms":100}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/executions", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var res executeResponse
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if res.Status != "timeout" {
		t.Fatalf("expected status timeout, got %q", res.Status)
	}
	if !res.TimedOut {
		t.Fatal("expected timed_out to be true")
	}
}

func TestExecuteInvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := NewExecutionHandler(&fakeExecutor{}, 1024)
	r := gin.New()
	r.POST("/api/v1/executions", h.Execute)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/executions", strings.NewReader("{"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assertErrorCode(t, w, http.StatusBadRequest, "invalid_json")
}

func TestExecuteBodyTooLarge(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := NewExecutionHandler(&fakeExecutor{}, 20)
	r := gin.New()
	r.POST("/api/v1/executions", h.Execute)

	body := `{"language":"python","code":"print('this is too big')"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/executions", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assertErrorCode(t, w, http.StatusRequestEntityTooLarge, "code_too_large")
}

func TestExecuteCodeTooLarge(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := NewExecutionHandler(&fakeExecutor{err: entity.ErrCodeTooLarge}, 1024)
	r := gin.New()
	r.POST("/api/v1/executions", h.Execute)

	body := `{"language":"python","code":"print('hello')"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/executions", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assertErrorCode(t, w, http.StatusRequestEntityTooLarge, "code_too_large")
}

func TestExecuteEmptyCode(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := NewExecutionHandler(&fakeExecutor{err: entity.ErrEmptyCode}, 1024)
	r := gin.New()
	r.POST("/api/v1/executions", h.Execute)

	body := `{"language":"python","code":""}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/executions", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assertErrorCode(t, w, http.StatusUnprocessableEntity, "validation_error")
}

func TestExecuteUnsupportedLanguage(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := NewExecutionHandler(&fakeExecutor{err: entity.ErrUnsupportedLanguage}, 1024)
	r := gin.New()
	r.POST("/api/v1/executions", h.Execute)

	body := `{"language":"ruby","code":"puts 'hi'"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/executions", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assertErrorCode(t, w, http.StatusUnprocessableEntity, "unsupported_language")
}

func TestExecuteRunnerUnavailable(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := NewExecutionHandler(&fakeExecutor{err: entity.ErrRunnerUnavailable}, 1024)
	r := gin.New()
	r.POST("/api/v1/executions", h.Execute)

	body := `{"language":"python","code":"print('hello')"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/executions", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assertErrorCode(t, w, http.StatusServiceUnavailable, "runner_unavailable")
}

func TestExecuteInternalError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := NewExecutionHandler(&fakeExecutor{err: errors.New("boom")}, 1024)
	r := gin.New()
	r.POST("/api/v1/executions", h.Execute)

	body := `{"language":"python","code":"print('hello')"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/executions", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assertErrorCode(t, w, http.StatusInternalServerError, "internal_error")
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
