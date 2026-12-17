package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"stocky/internal/domain"
)

type LedgerRepository struct {
	db *sql.DB
}

func NewLedgerRepository(db *sql.DB) *LedgerRepository {
	return &LedgerRepository{db: db}
}

func (r *LedgerRepository) CreateTransaction(ctx context.Context, transaction *domain.LedgerTransaction, entries []domain.LedgerEntry) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin ledger transaction: %w", err)
	}
	defer tx.Rollback()

	query := `INSERT INTO ledger_transactions (transaction_type,reward_event_id,description) VALUES ($1, $2, $3) RETURNING id, created_at`

	err = tx.QueryRowContext(
		ctx,
		query,
		transaction.TransactionType,
		transaction.RewardEventID,
		transaction.Description,
	).Scan(&transaction.ID, &transaction.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create ledger transaction: %w", err)
	}

	for i := range entries {
		entries[i].TransactionID = transaction.ID
		if err := insertLedgerEntry(ctx, tx, &entries[i]); err != nil {
			return fmt.Errorf("failed to create ledger entry: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit ledger transaction: %w", err)
	}

	return nil
}

func (r *LedgerRepository) GetPortfolioValueByUserID(ctx context.Context, userID int64) (float64, error) {

	holdings, err := r.getStockHoldings(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("failed to calculate portfolio value: %w", err)
	}

	var portfolioValue float64

	for _, holding := range holdings {
		if holding.Quantity > 0 {
			portfolioValue += holding.CurrentValueINR
		}
	}

	return portfolioValue, nil
}

func (r *LedgerRepository) GetPortfolioByUserID(ctx context.Context, userID int64) ([]domain.PortfolioHolding, error) {

	holdings, err := r.getStockHoldings(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get portfolio: %w", err)
	}

	portfolio := make([]domain.PortfolioHolding, 0, len(holdings))

	for _, holding := range holdings {
		if holding.Quantity > 0 {
			portfolio = append(portfolio, holding)
		}
	}

	return portfolio, nil
}

func (r *LedgerRepository) getStockHoldings(ctx context.Context, userID int64) ([]domain.PortfolioHolding, error) {

	query := `
		SELECT
			holdings.stock_symbol,
			holdings.total_quantity,
			holdings.total_quantity * latest_prices.price_inr AS current_value_inr
		FROM (
			SELECT
				la.stock_symbol,
				SUM(
					CASE
						WHEN le.entry_type = 'CREDIT' THEN le.stock_quantity
						WHEN le.entry_type = 'DEBIT' THEN -le.stock_quantity
					END
				) AS total_quantity
			FROM ledger_accounts la
			JOIN ledger_entries le ON le.account_id = la.id
			WHERE la.user_id = $1
			  AND la.asset_type = 'STOCK'
			GROUP BY la.stock_symbol
		) holdings
		JOIN LATERAL (
			SELECT sp.price_inr
			FROM stock_prices sp
			WHERE sp.stock_symbol = holdings.stock_symbol
			ORDER BY sp.fetched_at DESC, sp.id DESC
			LIMIT 1
		) latest_prices ON TRUE
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get stock holdings: %w", err)
	}
	defer rows.Close()

	holdings := make([]domain.PortfolioHolding, 0)

	for rows.Next() {
		var holding domain.PortfolioHolding

		if err := rows.Scan(
			&holding.StockSymbol,
			&holding.Quantity,
			&holding.CurrentValueINR,
		); err != nil {
			return nil, fmt.Errorf("failed to scan stock holdings: %w", err)
		}

		holdings = append(holdings, holding)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate stock holdings: %w", err)
	}

	return holdings, nil
}
