package usecase

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/platform/requestid"
)

func TestExecuteSnippetLogsStructuredExecution(t *testing.T) {
	runner := &fakeRunner{
		result: entity.Result{
			Status:     entity.StatusCompleted,
			Stdout:     "my-output",
			Stderr:     "my-stderr",
			ExitCode:   0,
			DurationMS: 42,
			CPUUserMS:  12,
			CPUSysMS:   3,
			MaxRSSKB:   9216,
		},
	}

	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))
	repo := &fakeExecutionRepository{}
	uc := NewExecuteSnippet(runner, repo, testLimits(), log, newTestMetrics())

	ctx := requestid.WithContext(context.Background(), "req-123")
	code := "print('hi')"
	result, err := uc.Execute(ctx, ExecuteSnippetInput{
		Language: "python",
		Code:     code,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	record := decodeLog(t, &buf)
	if record["level"] != "INFO" {
		t.Fatalf("expected level INFO, got %v", record["level"])
	}
	if record["msg"] != "execution finished" {
		t.Fatalf("expected msg %q, got %v", "execution finished", record["msg"])
	}
	if record["request_id"] != "req-123" {
		t.Fatalf("expected request_id %q, got %v", "req-123", record["request_id"])
	}
	if record["execution_id"] != result.ID {
		t.Fatalf("expected execution_id %q, got %v", result.ID, record["execution_id"])
	}
	if record["language"] != "python" {
		t.Fatalf("expected language %q, got %v", "python", record["language"])
	}
	if record["status"] != "completed" {
		t.Fatalf("expected status %q, got %v", "completed", record["status"])
	}
	if record["truncated"] != false {
		t.Fatalf("expected truncated false, got %v", record["truncated"])
	}

	expectedNumbers := map[string]float64{
		"duration_ms": 42,
		"exit_code":   0,
		"cpu_user_ms": 12,
		"cpu_sys_ms":  3,
		"max_rss_kb":  9216,
	}
	for key, want := range expectedNumbers {
		got, ok := record[key].(float64)
		if !ok || got != want {
			t.Fatalf("expected %s %v, got %v", key, want, record[key])
		}
	}

	logged := buf.String()
	for _, secret := range []string{code, "my-output", "my-stderr"} {
		if strings.Contains(logged, secret) {
			t.Fatalf("log must not contain %q: %s", secret, logged)
		}
	}
}

func TestExecuteSnippetLogsWarningForTimeout(t *testing.T) {
	runner := &fakeRunner{
		result: entity.Result{
			Status:     entity.StatusTimeout,
			Stdout:     "output-too-long",
			ExitCode:   -1,
			DurationMS: 5000,
			TimedOut:   true,
		},
	}

	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))
	repo := &fakeExecutionRepository{}
	uc := NewExecuteSnippet(runner, repo, testLimits(), log, newTestMetrics())

	_, err := uc.Execute(context.Background(), ExecuteSnippetInput{
		Language: "python",
		Code:     "print('hi')",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	record := decodeLog(t, &buf)
	if record["level"] != "WARN" {
		t.Fatalf("expected level WARN, got %v", record["level"])
	}
	if record["status"] != "timeout" {
		t.Fatalf("expected status %q, got %v", "timeout", record["status"])
	}
	if record["truncated"] != true {
		t.Fatalf("expected truncated true, got %v", record["truncated"])
	}
}

func TestExecuteSnippetLogsRunnerError(t *testing.T) {
	runner := &fakeRunner{err: errors.New("runner unavailable")}

	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))
	repo := &fakeExecutionRepository{}
	uc := NewExecuteSnippet(runner, repo, testLimits(), log, newTestMetrics())

	ctx := requestid.WithContext(context.Background(), "req-456")
	_, err := uc.Execute(ctx, ExecuteSnippetInput{
		Language: "python",
		Code:     "print('hi')",
	})
	if err == nil {
		t.Fatal("expected error")
	}

	record := decodeLog(t, &buf)
	if record["level"] != "ERROR" {
		t.Fatalf("expected level ERROR, got %v", record["level"])
	}
	if record["msg"] != "execution failed" {
		t.Fatalf("expected msg %q, got %v", "execution failed", record["msg"])
	}
	if record["request_id"] != "req-456" {
		t.Fatalf("expected request_id %q, got %v", "req-456", record["request_id"])
	}
	if record["language"] != "python" {
		t.Fatalf("expected language %q, got %v", "python", record["language"])
	}
}

func decodeLog(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()

	var record map[string]any
	if err := json.Unmarshal(buf.Bytes(), &record); err != nil {
		t.Fatalf("unmarshal log: %v", err)
	}
	return record
}
