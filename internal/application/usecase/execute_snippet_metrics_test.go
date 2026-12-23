package usecase

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
)

type finishedExecutionMetric struct {
	language   string
	status     string
	durationMS int64
	truncated  bool
}

type fakeMetrics struct {
	started           int
	finished          []finishedExecutionMetric
	runnerErrors      int
	persistenceErrors int
}

func (f *fakeMetrics) ObserveHTTPRequest(string, string, int, time.Duration) {}

func (f *fakeMetrics) RateLimited() {}

func (f *fakeMetrics) ConcurrencyRejected() {}

func (f *fakeMetrics) ExecutionStarted() {
	f.started++
}

func (f *fakeMetrics) ExecutionFinished(language, status string, durationMS int64, truncated bool) {
	f.finished = append(f.finished, finishedExecutionMetric{
		language:   language,
		status:     status,
		durationMS: durationMS,
		truncated:  truncated,
	})
}

func (f *fakeMetrics) RunnerError() {
	f.runnerErrors++
}

func (f *fakeMetrics) PersistenceError() {
	f.persistenceErrors++
}

func newTestMetrics() *fakeMetrics {
	return &fakeMetrics{}
}

func TestExecuteSnippetRecordsSuccessfulExecutionMetrics(t *testing.T) {
	runner := &fakeRunner{
		result: entity.Result{
			Status:     entity.StatusCompleted,
			Stdout:     "0123456789ABCDEF",
			DurationMS: 42,
		},
	}
	metrics := newTestMetrics()
	repo := &fakeExecutionRepository{}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	uc := NewExecuteSnippet(runner, repo, testLimits(), log, metrics)

	_, err := uc.Execute(context.Background(), ExecuteSnippetInput{
		Language: "python",
		Code:     "print(1)",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if metrics.started != 1 {
		t.Fatalf("expected 1 started execution, got %d", metrics.started)
	}
	if len(metrics.finished) != 1 {
		t.Fatalf("expected 1 finished execution, got %d", len(metrics.finished))
	}
	got := metrics.finished[0]
	if got.language != "python" || got.status != "completed" || got.durationMS != 42 || !got.truncated {
		t.Fatalf("unexpected finished metric: %+v", got)
	}
}

func TestExecuteSnippetRecordsTimeoutMetrics(t *testing.T) {
	runner := &fakeRunner{
		result: entity.Result{
			Status:     entity.StatusTimeout,
			DurationMS: 5000,
		},
	}
	metrics := newTestMetrics()
	repo := &fakeExecutionRepository{}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	uc := NewExecuteSnippet(runner, repo, testLimits(), log, metrics)

	_, err := uc.Execute(context.Background(), ExecuteSnippetInput{
		Language: "bash",
		Code:     "sleep 10",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(metrics.finished) != 1 {
		t.Fatalf("expected 1 finished execution, got %d", len(metrics.finished))
	}
	got := metrics.finished[0]
	if got.language != "bash" || got.status != "timeout" || got.durationMS != 5000 {
		t.Fatalf("unexpected finished metric: %+v", got)
	}
}

func TestExecuteSnippetRecordsRunnerErrorMetrics(t *testing.T) {
	runner := &fakeRunner{err: errors.New("runner unavailable")}
	metrics := newTestMetrics()
	repo := &fakeExecutionRepository{}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	uc := NewExecuteSnippet(runner, repo, testLimits(), log, metrics)

	_, err := uc.Execute(context.Background(), ExecuteSnippetInput{
		Language: "go",
		Code:     "package main",
	})
	if err == nil {
		t.Fatal("expected error")
	}

	if metrics.started != 1 {
		t.Fatalf("expected 1 started execution, got %d", metrics.started)
	}
	if len(metrics.finished) != 1 || metrics.finished[0].status != "error" {
		t.Fatalf("expected finished error metric, got %+v", metrics.finished)
	}
	if metrics.runnerErrors != 1 {
		t.Fatalf("expected 1 runner error, got %d", metrics.runnerErrors)
	}
}

func TestExecuteSnippetRecordsPersistenceErrorMetric(t *testing.T) {
	runner := &fakeRunner{
		result: entity.Result{Status: entity.StatusCompleted},
	}
	metrics := newTestMetrics()
	repo := &fakeExecutionRepository{saveErr: errors.New("database down")}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	uc := NewExecuteSnippet(runner, repo, testLimits(), log, metrics)

	_, err := uc.Execute(context.Background(), ExecuteSnippetInput{
		Language: "python",
		Code:     "print(1)",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if metrics.persistenceErrors != 1 {
		t.Fatalf("expected 1 persistence error, got %d", metrics.persistenceErrors)
	}
}

func TestExecuteSnippetSkipsMetricsOnValidationError(t *testing.T) {
	runner := &fakeRunner{}
	metrics := newTestMetrics()
	repo := &fakeExecutionRepository{}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	uc := NewExecuteSnippet(runner, repo, testLimits(), log, metrics)

	_, err := uc.Execute(context.Background(), ExecuteSnippetInput{
		Language: "ruby",
		Code:     "puts 'hi'",
	})
	if !errors.Is(err, entity.ErrUnsupportedLanguage) {
		t.Fatalf("expected %v, got %v", entity.ErrUnsupportedLanguage, err)
	}

	if metrics.started != 0 || len(metrics.finished) != 0 {
		t.Fatalf("expected no execution metrics, got started=%d finished=%d", metrics.started, len(metrics.finished))
	}
}
