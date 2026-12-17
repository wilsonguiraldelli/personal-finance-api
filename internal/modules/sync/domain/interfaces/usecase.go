package interfaces

import (
	"context"
	"time"

	"financeiro-api/internal/modules/sync/domain/model"
)

// ISyncUseCase devolve contas, cartões, faturas e lançamentos de from até hoje, já resolvidos.
type ISyncUseCase interface {
	Sync(ctx context.Context, from time.Time) (*model.Result, error)
}
