package priceprovider

import (
	"context"
	"errors"
	"strings"
	"time"

	"stocky/internal/domain"
)

type MockProvider struct{}

var mockPrices = map[string]float64{
	"RELIANCE": 1500.00,
	"TCS":      3500.00,
	"INFY":     1800.00,
}

func NewMockProvider() *MockProvider {
	return &MockProvider{}
}

func (p *MockProvider) GetPrice(ctx context.Context, stockSymbol string) (*domain.StockPrice, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	stockSymbol = strings.ToUpper(strings.TrimSpace(stockSymbol))

	price, exists := mockPrices[stockSymbol]
	if !exists {
		return nil, errors.New("stock price not available")
	}

	return &domain.StockPrice{
		StockSymbol: stockSymbol,
		PriceINR:    price,
		FetchedAt:   time.Now(),
	}, nil
}
