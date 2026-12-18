package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
)

func TestGetExecution(t *testing.T) {
	execution := entity.Execution{
		ID:       "exec-1",
		Language: entity.LanguagePython,
		Status:   entity.StatusCompleted,
	}
	repo := &fakeExecutionRepository{found: execution}
	uc := NewGetExecution(repo)

	result, err := uc.Execute(context.Background(), "exec-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.lastID != "exec-1" {
		t.Fatalf("expected id %q, got %q", "exec-1", repo.lastID)
	}
	if result != execution {
		t.Fatalf("unexpected execution: %+v", result)
	}
}

func TestGetExecutionNotFound(t *testing.T) {
	repo := &fakeExecutionRepository{findErr: entity.ErrExecutionNotFound}
	uc := NewGetExecution(repo)

	_, err := uc.Execute(context.Background(), "missing")
	if !errors.Is(err, entity.ErrExecutionNotFound) {
		t.Fatalf("expected %v, got %v", entity.ErrExecutionNotFound, err)
	}
}
