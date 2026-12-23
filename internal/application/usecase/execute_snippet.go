package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/application/port"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/platform/requestid"
)

type ExecuteSnippetInput struct {
	Language  string
	Code      string
	TimeoutMS int
	MemoryMB  int
}

type ExecuteSnippet struct {
	runner  port.Runner
	repo    port.ExecutionRepository
	limits  entity.Limits
	log     *slog.Logger
	metrics port.Metrics
}

func NewExecuteSnippet(runner port.Runner, repo port.ExecutionRepository, limits entity.Limits, log *slog.Logger, metrics port.Metrics) *ExecuteSnippet {
	return &ExecuteSnippet{
		runner:  runner,
		repo:    repo,
		limits:  limits,
		log:     log,
		metrics: metrics,
	}
}

func (uc *ExecuteSnippet) Execute(ctx context.Context, input ExecuteSnippetInput) (entity.Result, error) {
	language, err := entity.ParseLanguage(input.Language)
	if err != nil {
		return entity.Result{}, err
	}

	if input.Code == "" {
		return entity.Result{}, entity.ErrEmptyCode
	}

	if len(input.Code) > uc.limits.MaxCodeBytes {
		return entity.Result{}, entity.ErrCodeTooLarge
	}

	req := entity.ExecutionRequest{
		Language:  language,
		Code:      input.Code,
		TimeoutMS: uc.limits.ClampTimeout(input.TimeoutMS),
		MemoryMB:  uc.limits.ClampMemory(input.MemoryMB),
	}

	uc.metrics.ExecutionStarted()
	result, err := uc.runner.Run(ctx, req)
	if err != nil {
		uc.metrics.ExecutionFinished(string(language), "error", 0, false)
		uc.metrics.RunnerError()
		uc.log.Error("execution failed",
			"request_id", requestid.FromContext(ctx),
			"language", string(language),
			"error", err,
		)
		return entity.Result{}, err
	}

	result.ID = uuid.NewString()
	result.Stdout, result.Truncated = truncateOutput(result.Stdout, uc.limits.MaxOutputBytes, result.Truncated)
	result.Stderr, result.Truncated = truncateOutput(result.Stderr, uc.limits.MaxOutputBytes, result.Truncated)
	uc.metrics.ExecutionFinished(string(language), string(result.Status), result.DurationMS, result.Truncated)

	hash := sha256.Sum256([]byte(input.Code))
	execution := entity.Execution{
		ID:         result.ID,
		Language:   language,
		Status:     result.Status,
		ExitCode:   result.ExitCode,
		DurationMS: result.DurationMS,
		CPUUserMS:  result.CPUUserMS,
		CPUSysMS:   result.CPUSysMS,
		MaxRSSKB:   result.MaxRSSKB,
		CodeSHA256: hex.EncodeToString(hash[:]),
		Truncated:  result.Truncated,
		CreatedAt:  time.Now().UTC(),
	}

	if err := uc.repo.Save(ctx, execution); err != nil {
		uc.metrics.PersistenceError()
		uc.log.Warn("failed to save execution",
			"request_id", requestid.FromContext(ctx),
			"execution_id", execution.ID,
			"error", err,
		)
	}

	attrs := []any{
		"request_id", requestid.FromContext(ctx),
		"execution_id", execution.ID,
		"language", string(execution.Language),
		"status", string(execution.Status),
		"duration_ms", execution.DurationMS,
		"exit_code", execution.ExitCode,
		"cpu_user_ms", execution.CPUUserMS,
		"cpu_sys_ms", execution.CPUSysMS,
		"max_rss_kb", execution.MaxRSSKB,
		"truncated", execution.Truncated,
	}
	if execution.Status == entity.StatusTimeout || execution.Truncated {
		uc.log.Warn("execution finished", attrs...)
	} else {
		uc.log.Info("execution finished", attrs...)
	}

	return result, nil
}

func truncateOutput(value string, max int, truncated bool) (string, bool) {
	if max <= 0 || len(value) <= max {
		return value, truncated
	}
	return value[:max], true
}
