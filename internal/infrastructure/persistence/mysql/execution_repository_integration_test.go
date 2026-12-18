//go:build integration

package mysql

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
)

func integrationDB(t *testing.T) *sqlx.DB {
	t.Helper()

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&loc=UTC&charset=utf8mb4",
		envOr("DB_USER", "sandbox"),
		envOr("DB_PASSWORD", "sandbox"),
		envOr("DB_HOST", "127.0.0.1"),
		envOr("DB_PORT", "3306"),
		envOr("DB_NAME", "sandbox_runner"),
	)

	db, err := sqlx.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("open MySQL: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	if err := db.Ping(); err != nil {
		t.Fatalf("ping MySQL: %v", err)
	}

	migration, err := os.ReadFile("../../../../migrations/0001_create_executions.up.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	if _, err := db.Exec(string(migration)); err != nil {
		t.Fatalf("apply migration: %v", err)
	}

	return db
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func TestExecutionRepositorySaveAndFindByID(t *testing.T) {
	db := integrationDB(t)
	repo := NewExecutionRepository(db)
	ctx := context.Background()

	createdAt := time.Date(2026, 12, 18, 10, 30, 0, 123456000, time.UTC)
	executions := []entity.Execution{
		{
			ID:         uuid.NewString(),
			Language:   entity.LanguagePython,
			Status:     entity.StatusCompleted,
			ExitCode:   0,
			DurationMS: 42,
			CPUUserMS:  12,
			CPUSysMS:   3,
			MaxRSSKB:   9216,
			CodeSHA256: strings.Repeat("a", 64),
			Truncated:  false,
			CreatedAt:  createdAt,
		},
		{
			ID:         uuid.NewString(),
			Language:   entity.LanguageBash,
			Status:     entity.StatusTimeout,
			ExitCode:   -1,
			DurationMS: 5000,
			CodeSHA256: strings.Repeat("b", 64),
			Truncated:  true,
			CreatedAt:  createdAt.Add(time.Second),
		},
	}

	t.Cleanup(func() {
		for _, execution := range executions {
			_, _ = db.Exec("DELETE FROM executions WHERE id = ?", execution.ID)
		}
	})

	for _, execution := range executions {
		if err := repo.Save(ctx, execution); err != nil {
			t.Fatalf("save execution: %v", err)
		}

		got, err := repo.FindByID(ctx, execution.ID)
		if err != nil {
			t.Fatalf("find execution: %v", err)
		}

		if got.ID != execution.ID {
			t.Fatalf("expected id %q, got %q", execution.ID, got.ID)
		}
		if got.Language != execution.Language {
			t.Fatalf("expected language %q, got %q", execution.Language, got.Language)
		}
		if got.Status != execution.Status {
			t.Fatalf("expected status %q, got %q", execution.Status, got.Status)
		}
		if got.ExitCode != execution.ExitCode {
			t.Fatalf("expected exit code %d, got %d", execution.ExitCode, got.ExitCode)
		}
		if got.DurationMS != execution.DurationMS {
			t.Fatalf("expected duration %d, got %d", execution.DurationMS, got.DurationMS)
		}
		if got.CPUUserMS != execution.CPUUserMS || got.CPUSysMS != execution.CPUSysMS {
			t.Fatalf("unexpected cpu metadata: %+v", got)
		}
		if got.MaxRSSKB != execution.MaxRSSKB {
			t.Fatalf("expected max rss %d, got %d", execution.MaxRSSKB, got.MaxRSSKB)
		}
		if got.CodeSHA256 != execution.CodeSHA256 {
			t.Fatalf("expected code sha256 %q, got %q", execution.CodeSHA256, got.CodeSHA256)
		}
		if got.Truncated != execution.Truncated {
			t.Fatalf("expected truncated %t, got %t", execution.Truncated, got.Truncated)
		}
		if !got.CreatedAt.Equal(execution.CreatedAt) {
			t.Fatalf("expected created_at %s, got %s", execution.CreatedAt, got.CreatedAt)
		}
		if got.CreatedAt.Location() != time.UTC {
			t.Fatalf("expected UTC created_at, got %s", got.CreatedAt.Location())
		}
	}
}

func TestExecutionRepositoryFindByIDNotFound(t *testing.T) {
	db := integrationDB(t)
	repo := NewExecutionRepository(db)

	_, err := repo.FindByID(context.Background(), uuid.NewString())
	if !errors.Is(err, entity.ErrExecutionNotFound) {
		t.Fatalf("expected %v, got %v", entity.ErrExecutionNotFound, err)
	}
}
