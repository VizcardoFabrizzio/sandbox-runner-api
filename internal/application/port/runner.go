package port

import (
	"context"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
)

type Runner interface {
	Run(ctx context.Context, req entity.ExecutionRequest) (entity.Result, error)
}
