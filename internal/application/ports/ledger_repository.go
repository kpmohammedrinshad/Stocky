package ports

import (
	"context"

	"stocky/internal/domain"
)

type LedgerRepository interface {
	CreateTransaction(ctx context.Context, transaction *domain.LedgerTransaction, entries []domain.LedgerEntry) error
	GetPortfolioValueByUserID(ctx context.Context, userID int64) (float64, error)
	GetPortfolioByUserID(ctx context.Context, userID int64) ([]domain.PortfolioHolding, error)
}
