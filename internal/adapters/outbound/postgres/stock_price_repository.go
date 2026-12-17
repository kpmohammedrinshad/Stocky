package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"stocky/internal/domain"
)

type StockPriceRepository struct {
	db *sql.DB
}

func NewStockPriceRepository(db *sql.DB) *StockPriceRepository {
	return &StockPriceRepository{db: db}
}

func (r *StockPriceRepository) Create(ctx context.Context, price *domain.StockPrice) error {
	query := `INSERT INTO stock_prices (stock_symbol,price_inr,fetched_at) VALUES ($1, $2, $3) RETURNING id, created_at`

	err := r.db.QueryRowContext(ctx, query, price.StockSymbol, price.PriceINR, price.FetchedAt).Scan(&price.ID, &price.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create stock price: %w", err)
	}

	return nil
}

func (r *StockPriceRepository) GetLatestBySymbol(ctx context.Context, symbol string) (*domain.StockPrice, error) {
	query := `SELECT id,stock_symbol,price_inr,fetched_at,created_at FROM stock_prices WHERE stock_symbol = $1 ORDER BY fetched_at DESC, id DESC LIMIT 1`

	price := &domain.StockPrice{}

	err := r.db.QueryRowContext(ctx, query, symbol).Scan(
		&price.ID,
		&price.StockSymbol,
		&price.PriceINR,
		&price.FetchedAt,
		&price.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}

		return nil, fmt.Errorf("failed to get latest stock price: %w", err)
	}

	return price, nil
}

func (r *StockPriceRepository) GetLatestPrices(ctx context.Context) ([]domain.StockPrice, error) {
	query := `SELECT DISTINCT ON (stock_symbol) id,stock_symbol,price_inr,fetched_at,created_at FROM stock_prices ORDER BY stock_symbol, fetched_at DESC, id DESC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get latest stock prices: %w", err)
	}
	defer rows.Close()

	var prices []domain.StockPrice

	for rows.Next() {
		var price domain.StockPrice
		err := rows.Scan(
			&price.ID,
			&price.StockSymbol,
			&price.PriceINR,
			&price.FetchedAt,
			&price.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan stock price: %w", err)
		}

		prices = append(prices, price)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate stock prices: %w", err)
	}

	return prices, nil
}
