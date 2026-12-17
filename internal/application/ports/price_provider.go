package ports

import (
	"context"

	"stocky/internal/domain"
)

type PriceProvider interface {
	GetPrice(ctx context.Context, stockSymbol string) (*domain.StockPrice, error)
}
