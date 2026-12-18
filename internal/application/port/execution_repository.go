package port

import (
	"context"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
)

type ExecutionRepository interface {
	Save(ctx context.Context, execution entity.Execution) error
	FindByID(ctx context.Context, id string) (entity.Execution, error)
}
