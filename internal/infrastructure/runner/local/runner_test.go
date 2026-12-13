package local

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
)

func TestRunPythonSuccess(t *testing.T) {
	runner := NewRunner(0)

	result, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.LanguagePython,
		Code:      "print('hello')",
		TimeoutMS: 2000,
		MemoryMB:  128,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Status != entity.StatusCompleted {
		t.Fatalf("expected status %q, got %q", entity.StatusCompleted, result.Status)
	}
	if strings.TrimSpace(result.Stdout) != "hello" {
		t.Fatalf("expected stdout 'hello', got %q", result.Stdout)
	}
	if result.ExitCode != 0 {
		t.Fatalf("expected exit code 0, got %d", result.ExitCode)
	}
	if result.TimedOut {
		t.Fatal("expected timedOut to be false")
	}
}

func TestRunBashSuccess(t *testing.T) {
	runner := NewRunner(0)

	result, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.LanguageBash,
		Code:      "echo hello",
		TimeoutMS: 2000,
		MemoryMB:  128,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Status != entity.StatusCompleted {
		t.Fatalf("expected status %q, got %q", entity.StatusCompleted, result.Status)
	}
	if strings.TrimSpace(result.Stdout) != "hello" {
		t.Fatalf("expected stdout 'hello', got %q", result.Stdout)
	}
}

func TestRunPythonTimeout(t *testing.T) {
	runner := NewRunner(0)

	start := time.Now()
	result, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.LanguagePython,
		Code:      "while True: pass",
		TimeoutMS: 200,
		MemoryMB:  128,
	})
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != entity.StatusTimeout {
		t.Fatalf("expected status %q, got %q", entity.StatusTimeout, result.Status)
	}
	if !result.TimedOut {
		t.Fatal("expected timedOut to be true")
	}
	if result.ExitCode != -1 {
		t.Fatalf("expected exit code -1, got %d", result.ExitCode)
	}
	if elapsed > 3*time.Second {
		t.Fatalf("expected runner to stop quickly, took %v", elapsed)
	}
}

func TestRunPythonError(t *testing.T) {
	runner := NewRunner(0)

	result, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.LanguagePython,
		Code:      "import sys; sys.exit(2)",
		TimeoutMS: 2000,
		MemoryMB:  128,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Status != entity.StatusFailed {
		t.Fatalf("expected status %q, got %q", entity.StatusFailed, result.Status)
	}
	if result.ExitCode != 2 {
		t.Fatalf("expected exit code 2, got %d", result.ExitCode)
	}
}

func TestRunUnsupportedLanguage(t *testing.T) {
	runner := NewRunner(0)

	_, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.Language("ruby"),
		Code:      "puts 'hi'",
		TimeoutMS: 1000,
		MemoryMB:  128,
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRunGoSuccess(t *testing.T) {
	runner := NewRunner(0)

	result, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.LanguageGo,
		Code:      "package main\nimport \"fmt\"\nfunc main(){ fmt.Print(\"hello\") }",
		TimeoutMS: 5000,
		MemoryMB:  256,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Status != entity.StatusCompleted {
		t.Fatalf("expected status %q, got %q (stderr: %s)", entity.StatusCompleted, result.Status, result.Stderr)
	}
	if strings.TrimSpace(result.Stdout) != "hello" {
		t.Fatalf("expected stdout 'hello', got %q", result.Stdout)
	}
}

func TestRunOutputTruncated(t *testing.T) {
	runner := NewRunner(20)

	result, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.LanguagePython,
		Code:      "print('abcdefghijklmnopqrstuvwxyz')",
		TimeoutMS: 2000,
		MemoryMB:  128,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result.Truncated {
		t.Fatal("expected output to be truncated")
	}
	if len(result.Stdout) != 20 {
		t.Fatalf("expected stdout length 20, got %d", len(result.Stdout))
	}
}

func TestRunMemoryLimit(t *testing.T) {
	runner := NewRunner(1024)

	result, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.LanguagePython,
		Code:      "x = 'a' * (256 * 1024 * 1024)\nprint(len(x))",
		TimeoutMS: 2000,
		MemoryMB:  64,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Status == entity.StatusCompleted {
		t.Fatalf("expected memory limit failure, got completed with stdout %q", result.Stdout)
	}
}
