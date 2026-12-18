package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
)

type ExecutionRepository struct {
	db *sqlx.DB
}

func NewExecutionRepository(db *sqlx.DB) *ExecutionRepository {
	return &ExecutionRepository{db: db}
}

type executionRow struct {
	ID         string    `db:"id"`
	Language   string    `db:"language"`
	Status     string    `db:"status"`
	ExitCode   *int      `db:"exit_code"`
	DurationMS int64     `db:"duration_ms"`
	CPUUserMS  int64     `db:"cpu_user_ms"`
	CPUSysMS   int64     `db:"cpu_sys_ms"`
	MaxRSSKB   int64     `db:"max_rss_kb"`
	CodeSHA256 string    `db:"code_sha256"`
	Truncated  bool      `db:"truncated"`
	CreatedAt  time.Time `db:"created_at"`
}

func (r *ExecutionRepository) Save(ctx context.Context, execution entity.Execution) error {
	const query = `INSERT INTO executions
		(id, language, status, exit_code, duration_ms, cpu_user_ms, cpu_sys_ms,
		 max_rss_kb, code_sha256, truncated, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := r.db.ExecContext(ctx, query,
		execution.ID,
		string(execution.Language),
		string(execution.Status),
		execution.ExitCode,
		execution.DurationMS,
		execution.CPUUserMS,
		execution.CPUSysMS,
		execution.MaxRSSKB,
		execution.CodeSHA256,
		execution.Truncated,
		execution.CreatedAt.UTC(),
	)
	if err != nil {
		return fmt.Errorf("save execution: %w", err)
	}

	return nil
}

func (r *ExecutionRepository) FindByID(ctx context.Context, id string) (entity.Execution, error) {
	const query = `SELECT id, language, status, exit_code, duration_ms, cpu_user_ms,
		cpu_sys_ms, max_rss_kb, code_sha256, truncated, created_at
		FROM executions
		WHERE id = ?`

	var row executionRow
	if err := r.db.GetContext(ctx, &row, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.Execution{}, entity.ErrExecutionNotFound
		}
		return entity.Execution{}, fmt.Errorf("find execution: %w", err)
	}

	return toExecution(row), nil
}

func toExecution(row executionRow) entity.Execution {
	exitCode := -1
	if row.ExitCode != nil {
		exitCode = *row.ExitCode
	}

	return entity.Execution{
		ID:         row.ID,
		Language:   entity.Language(row.Language),
		Status:     entity.Status(row.Status),
		ExitCode:   exitCode,
		DurationMS: row.DurationMS,
		CPUUserMS:  row.CPUUserMS,
		CPUSysMS:   row.CPUSysMS,
		MaxRSSKB:   row.MaxRSSKB,
		CodeSHA256: row.CodeSHA256,
		Truncated:  row.Truncated,
		CreatedAt:  row.CreatedAt.UTC(),
	}
}
