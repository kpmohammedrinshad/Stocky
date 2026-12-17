package ports

import (
	"context"
	"stocky/internal/domain"
)

type FeeProvider interface {
	CalculateFees(ctx context.Context, purchaseValue float64) (*domain.FeeBreakdown, error)
}
