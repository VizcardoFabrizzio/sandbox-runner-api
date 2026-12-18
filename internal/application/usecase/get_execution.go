package usecase

import (
	"context"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/application/port"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
)

type GetExecution struct {
	repo port.ExecutionRepository
}

func NewGetExecution(repo port.ExecutionRepository) *GetExecution {
	return &GetExecution{repo: repo}
}

func (uc *GetExecution) Execute(ctx context.Context, id string) (entity.Execution, error) {
	return uc.repo.FindByID(ctx, id)
}
