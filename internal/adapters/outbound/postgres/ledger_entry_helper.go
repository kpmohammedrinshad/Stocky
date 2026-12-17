package postgres

import (
	"context"
	"database/sql"

	"stocky/internal/domain"
)

func insertLedgerEntry(ctx context.Context, tx *sql.Tx, entry *domain.LedgerEntry) error {
	query := `
		INSERT INTO ledger_entries (
			transaction_id,
			account_id,
			entry_type,
			amount_inr,
			stock_quantity
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`

	err := tx.QueryRowContext(
		ctx,
		query,
		entry.TransactionID,
		entry.AccountID,
		entry.EntryType,
		entry.AmountINR,
		entry.StockQuantity,
	).Scan(&entry.ID, &entry.CreatedAt)

	return err
}
