package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/application/port"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
)

type ExecuteSnippetInput struct {
	Language  string
	Code      string
	TimeoutMS int
	MemoryMB  int
}

type ExecuteSnippet struct {
	runner port.Runner
	limits entity.Limits
}

func NewExecuteSnippet(runner port.Runner, limits entity.Limits) *ExecuteSnippet {
	return &ExecuteSnippet{
		runner: runner,
		limits: limits,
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

	result, err := uc.runner.Run(ctx, req)
	if err != nil {
		return entity.Result{}, err
	}

	result.ID = uuid.NewString()
	result.Stdout, result.Truncated = truncateOutput(result.Stdout, uc.limits.MaxOutputBytes, result.Truncated)
	result.Stderr, result.Truncated = truncateOutput(result.Stderr, uc.limits.MaxOutputBytes, result.Truncated)

	return result, nil
}

func truncateOutput(value string, max int, truncated bool) (string, bool) {
	if max <= 0 || len(value) <= max {
		return value, truncated
	}
	return value[:max], true
}
