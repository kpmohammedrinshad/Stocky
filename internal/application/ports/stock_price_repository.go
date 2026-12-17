package ports

import (
	"context"

	"stocky/internal/domain"
)

type StockPriceRepository interface {
	Create(ctx context.Context, price *domain.StockPrice) error
	GetLatestBySymbol(ctx context.Context, symbol string) (*domain.StockPrice, error)
	GetLatestPrices(ctx context.Context) ([]domain.StockPrice, error)
}
