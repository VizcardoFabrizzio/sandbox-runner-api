package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/application/port"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
)

type fakeRunner struct {
	result    entity.Result
	err       error
	lastInput entity.ExecutionRequest
	called    bool
}

func (f *fakeRunner) Run(_ context.Context, req entity.ExecutionRequest) (entity.Result, error) {
	f.called = true
	f.lastInput = req
	return f.result, f.err
}

type fakeExecutionRepository struct {
	saved   []entity.Execution
	saveErr error
	found   entity.Execution
	findErr error
	lastID  string
}

func (f *fakeExecutionRepository) Save(_ context.Context, execution entity.Execution) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.saved = append(f.saved, execution)
	return nil
}

func (f *fakeExecutionRepository) FindByID(_ context.Context, id string) (entity.Execution, error) {
	f.lastID = id
	return f.found, f.findErr
}

func newTestExecuteSnippet(runner port.Runner) (*ExecuteSnippet, *fakeExecutionRepository) {
	repo := &fakeExecutionRepository{}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewExecuteSnippet(runner, repo, testLimits(), log), repo
}

func testLimits() entity.Limits {
	return entity.Limits{
		MaxCodeBytes:     20,
		MinTimeoutMS:     100,
		DefaultTimeoutMS: 3000,
		MaxTimeoutMS:     5000,
		MinMemoryMB:      16,
		DefaultMemoryMB:  128,
		MaxMemoryMB:      256,
		MaxOutputBytes:   10,
	}
}

func TestExecuteSnippetSuccess(t *testing.T) {
	runner := &fakeRunner{
		result: entity.Result{
			Status:     entity.StatusCompleted,
			Stdout:     "ok",
			ExitCode:   0,
			DurationMS: 5,
		},
	}
	uc, _ := newTestExecuteSnippet(runner)

	result, err := uc.Execute(context.Background(), ExecuteSnippetInput{
		Language:  "python",
		Code:      "print('ok')",
		TimeoutMS: 2000,
		MemoryMB:  64,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !runner.called {
		t.Fatal("expected runner to be called")
	}
	if runner.lastInput.Language != entity.LanguagePython {
		t.Fatalf("expected language %q, got %q", entity.LanguagePython, runner.lastInput.Language)
	}
	if runner.lastInput.TimeoutMS != 2000 {
		t.Fatalf("expected timeout 2000, got %d", runner.lastInput.TimeoutMS)
	}
	if runner.lastInput.MemoryMB != 64 {
		t.Fatalf("expected memory 64, got %d", runner.lastInput.MemoryMB)
	}
	if result.Status != entity.StatusCompleted {
		t.Fatalf("expected status %q, got %q", entity.StatusCompleted, result.Status)
	}
}

func TestExecuteSnippetInvalidLanguage(t *testing.T) {
	runner := &fakeRunner{}
	uc, _ := newTestExecuteSnippet(runner)

	_, err := uc.Execute(context.Background(), ExecuteSnippetInput{
		Language: "ruby",
		Code:     "puts 'hi'",
	})
	if !errors.Is(err, entity.ErrUnsupportedLanguage) {
		t.Fatalf("expected %v, got %v", entity.ErrUnsupportedLanguage, err)
	}
	if runner.called {
		t.Fatal("runner should not be called")
	}
}

func TestExecuteSnippetEmptyCode(t *testing.T) {
	runner := &fakeRunner{}
	uc, _ := newTestExecuteSnippet(runner)

	_, err := uc.Execute(context.Background(), ExecuteSnippetInput{
		Language: "python",
		Code:     "",
	})
	if !errors.Is(err, entity.ErrEmptyCode) {
		t.Fatalf("expected %v, got %v", entity.ErrEmptyCode, err)
	}
	if runner.called {
		t.Fatal("runner should not be called")
	}
}

func TestExecuteSnippetCodeTooLarge(t *testing.T) {
	runner := &fakeRunner{}
	uc, _ := newTestExecuteSnippet(runner)

	_, err := uc.Execute(context.Background(), ExecuteSnippetInput{
		Language: "python",
		Code:     "print('this is too long')",
	})
	if !errors.Is(err, entity.ErrCodeTooLarge) {
		t.Fatalf("expected %v, got %v", entity.ErrCodeTooLarge, err)
	}
	if runner.called {
		t.Fatal("runner should not be called")
	}
}

func TestExecuteSnippetClampsLimits(t *testing.T) {
	runner := &fakeRunner{
		result: entity.Result{Status: entity.StatusCompleted},
	}
	uc, _ := newTestExecuteSnippet(runner)

	_, err := uc.Execute(context.Background(), ExecuteSnippetInput{
		Language:  "python",
		Code:      "print(1)",
		TimeoutMS: 99999,
		MemoryMB:  1,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if runner.lastInput.TimeoutMS != 5000 {
		t.Fatalf("expected timeout 5000, got %d", runner.lastInput.TimeoutMS)
	}
	if runner.lastInput.MemoryMB != 16 {
		t.Fatalf("expected memory 16, got %d", runner.lastInput.MemoryMB)
	}
}

func TestExecuteSnippetTimeoutResult(t *testing.T) {
	runner := &fakeRunner{
		result: entity.Result{
			Status:   entity.StatusTimeout,
			ExitCode: -1,
			TimedOut: true,
		},
	}
	uc, _ := newTestExecuteSnippet(runner)

	result, err := uc.Execute(context.Background(), ExecuteSnippetInput{
		Language: "python",
		Code:     "while True: pass",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != entity.StatusTimeout {
		t.Fatalf("expected status %q, got %q", entity.StatusTimeout, result.Status)
	}
	if !result.TimedOut {
		t.Fatal("expected timed out result")
	}
}

func TestExecuteSnippetTruncatesOutput(t *testing.T) {
	runner := &fakeRunner{
		result: entity.Result{
			Status: entity.StatusCompleted,
			Stdout: "0123456789ABCDEF",
			Stderr: "err-too-long",
		},
	}
	uc, _ := newTestExecuteSnippet(runner)

	result, err := uc.Execute(context.Background(), ExecuteSnippetInput{
		Language: "python",
		Code:     "print('x')",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Stdout != "0123456789" {
		t.Fatalf("expected truncated stdout, got %q", result.Stdout)
	}
	if result.Stderr != "err-too-lo" {
		t.Fatalf("expected truncated stderr, got %q", result.Stderr)
	}
	if !result.Truncated {
		t.Fatal("expected truncated to be true")
	}
}

func TestExecuteSnippetRunnerError(t *testing.T) {
	runner := &fakeRunner{
		err: errors.New("runner unavailable"),
	}
	uc, _ := newTestExecuteSnippet(runner)

	_, err := uc.Execute(context.Background(), ExecuteSnippetInput{
		Language: "python",
		Code:     "print(1)",
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if runner.called != true {
		t.Fatal("expected runner to be called")
	}
}

func TestExecuteSnippetSavesMetadata(t *testing.T) {
	runner := &fakeRunner{
		result: entity.Result{
			Status:     entity.StatusCompleted,
			Stdout:     "ok",
			ExitCode:   0,
			DurationMS: 42,
			CPUUserMS:  12,
			CPUSysMS:   3,
			MaxRSSKB:   9216,
		},
	}
	uc, repo := newTestExecuteSnippet(runner)

	code := "print('ok')"
	result, err := uc.Execute(context.Background(), ExecuteSnippetInput{
		Language: "python",
		Code:     code,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(repo.saved) != 1 {
		t.Fatalf("expected 1 saved execution, got %d", len(repo.saved))
	}

	saved := repo.saved[0]
	if saved.ID != result.ID {
		t.Fatalf("expected id %q, got %q", result.ID, saved.ID)
	}
	if saved.Language != entity.LanguagePython {
		t.Fatalf("expected language %q, got %q", entity.LanguagePython, saved.Language)
	}
	if saved.Status != entity.StatusCompleted {
		t.Fatalf("expected status %q, got %q", entity.StatusCompleted, saved.Status)
	}
	if saved.DurationMS != 42 {
		t.Fatalf("expected duration 42, got %d", saved.DurationMS)
	}
	if saved.CPUUserMS != 12 || saved.CPUSysMS != 3 || saved.MaxRSSKB != 9216 {
		t.Fatalf("unexpected resource metadata: %+v", saved)
	}

	hash := sha256.Sum256([]byte(code))
	expectedHash := hex.EncodeToString(hash[:])
	if saved.CodeSHA256 != expectedHash {
		t.Fatalf("expected code hash %q, got %q", expectedHash, saved.CodeSHA256)
	}
	if saved.CreatedAt.IsZero() {
		t.Fatal("expected created_at to be set")
	}
	if saved.CreatedAt.Location() != time.UTC {
		t.Fatalf("expected UTC created_at, got %s", saved.CreatedAt.Location())
	}
}

func TestExecuteSnippetContinuesWhenSaveFails(t *testing.T) {
	runner := &fakeRunner{
		result: entity.Result{
			Status: entity.StatusCompleted,
			Stdout: "ok",
		},
	}
	uc, repo := newTestExecuteSnippet(runner)
	repo.saveErr = errors.New("database down")

	result, err := uc.Execute(context.Background(), ExecuteSnippetInput{
		Language: "python",
		Code:     "print('ok')",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.Stdout != "ok" {
		t.Fatalf("expected stdout %q, got %q", "ok", result.Stdout)
	}
}
