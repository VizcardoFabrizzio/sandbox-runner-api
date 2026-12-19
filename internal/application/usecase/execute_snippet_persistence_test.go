package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
)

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
