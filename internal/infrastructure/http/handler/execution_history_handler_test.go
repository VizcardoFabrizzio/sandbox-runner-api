package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
)

type fakeExecutionGetter struct {
	execution entity.Execution
	err       error
	id        string
}

func (f *fakeExecutionGetter) Execute(_ context.Context, id string) (entity.Execution, error) {
	f.id = id
	return f.execution, f.err
}

func TestGetExecutionSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)

	createdAt := time.Date(2026, 12, 18, 10, 30, 0, 123456000, time.UTC)
	getter := &fakeExecutionGetter{
		execution: entity.Execution{
			ID:         "exec-1",
			Language:   entity.LanguagePython,
			Status:     entity.StatusCompleted,
			ExitCode:   0,
			DurationMS: 42,
			CPUUserMS:  12,
			CPUSysMS:   3,
			MaxRSSKB:   9216,
			CodeSHA256: "b5d4045c3f466fa91fe2cc6abe79232a1a57cdf104f7a26e716e0a1e2789df78",
			Truncated:  false,
			CreatedAt:  createdAt,
		},
	}
	h := NewExecutionHistoryHandler(getter)

	r := gin.New()
	r.GET("/executions/:id", h.Get)

	req := httptest.NewRequest(http.MethodGet, "/executions/exec-1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}
	if getter.id != "exec-1" {
		t.Fatalf("expected id %q, got %q", "exec-1", getter.id)
	}

	var res executionHistoryResponse
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if res.ID != "exec-1" {
		t.Fatalf("expected id %q, got %q", "exec-1", res.ID)
	}
	if res.Language != "python" {
		t.Fatalf("expected language %q, got %q", "python", res.Language)
	}
	if res.Status != "completed" {
		t.Fatalf("expected status %q, got %q", "completed", res.Status)
	}
	if res.ExitCode != 0 {
		t.Fatalf("expected exit code 0, got %d", res.ExitCode)
	}
	if res.DurationMS != 42 {
		t.Fatalf("expected duration 42, got %d", res.DurationMS)
	}
	if res.CPUUserMS != 12 || res.CPUSysMS != 3 || res.MaxRSSKB != 9216 {
		t.Fatalf("unexpected resource metadata: %+v", res)
	}
	if res.CodeSHA256 != "b5d4045c3f466fa91fe2cc6abe79232a1a57cdf104f7a26e716e0a1e2789df78" {
		t.Fatalf("unexpected code sha256: %q", res.CodeSHA256)
	}
	if res.Truncated {
		t.Fatal("expected truncated to be false")
	}
	if res.CreatedAt != "2026-12-18T10:30:00Z" {
		t.Fatalf("expected created_at %q, got %q", "2026-12-18T10:30:00Z", res.CreatedAt)
	}
}

func TestGetExecutionNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	getter := &fakeExecutionGetter{err: entity.ErrExecutionNotFound}
	h := NewExecutionHistoryHandler(getter)

	r := gin.New()
	r.GET("/executions/:id", h.Get)

	req := httptest.NewRequest(http.MethodGet, "/executions/missing", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assertErrorCode(t, w, http.StatusNotFound, "execution_not_found")
}

func TestGetExecutionInternalError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	getter := &fakeExecutionGetter{err: errors.New("database down")}
	h := NewExecutionHistoryHandler(getter)

	r := gin.New()
	r.GET("/executions/:id", h.Get)

	req := httptest.NewRequest(http.MethodGet, "/executions/exec-1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assertErrorCode(t, w, http.StatusInternalServerError, "internal_error")
}
