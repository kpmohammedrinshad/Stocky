package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"stocky/internal/application"
	"stocky/internal/domain"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
)

type RewardRepository struct {
	db *sql.DB
}

func NewRewardRepository(db *sql.DB) *RewardRepository {
	return &RewardRepository{db: db}
}

func (r *RewardRepository) Create(ctx context.Context, reward *domain.Reward, stockPrice *domain.StockPrice, purchaseCost float64, feeBreakdown *domain.FeeBreakdown) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin reward transaction: %w", err)
	}
	defer tx.Rollback()

	rewardQuery := `
    INSERT INTO reward_events (
        user_id,
        stock_symbol,
        quantity,
        reward_reason,
        idempotency_key,
        rewarded_at,
        stock_price_inr
    )
    VALUES ($1, $2, $3, $4, $5, $6, $7)
    RETURNING id, created_at
`

	err = tx.QueryRowContext(
		ctx,
		rewardQuery,
		reward.UserID,
		reward.StockSymbol,
		reward.Quantity,
		reward.RewardReason,
		reward.IdempotencyKey,
		reward.RewardedAt,
		stockPrice.PriceINR,
	).Scan(&reward.ID, &reward.CreatedAt)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) &&
			pgErr.Code == pgerrcode.UniqueViolation &&
			pgErr.ConstraintName == "reward_events_idempotency_key_key" {

			return fmt.Errorf(
				"%w: idempotency key already exists",
				application.ErrConflict,
			)
		}

		return fmt.Errorf("failed to create reward: %w", err)
	}

	var stockAccountID int64

	err = tx.QueryRowContext(ctx, `
    SELECT id FROM ledger_accounts
    WHERE account_type = 'ASSET'
      AND asset_type = 'STOCK'
      AND stock_symbol = $1
    LIMIT 1
`, reward.StockSymbol).Scan(&stockAccountID)
	if err != nil {
		return fmt.Errorf("failed to find stock inventory account: %w", err)
	}

	var userHoldingsAccountID int64

	err = tx.QueryRowContext(ctx, `
    SELECT id
    FROM ledger_accounts
    WHERE user_id = $1
      AND stock_symbol = $2
      AND account_type = 'LIABILITY'
      AND asset_type = 'STOCK'
    LIMIT 1
`, reward.UserID, reward.StockSymbol).Scan(&userHoldingsAccountID)

	if err != nil {
		if err != sql.ErrNoRows {
			return fmt.Errorf("failed to find user holdings account: %w", err)
		}

		accountName := fmt.Sprintf("User Holdings - %d - %s", reward.UserID, reward.StockSymbol)

		err = tx.QueryRowContext(ctx, `
    INSERT INTO ledger_accounts (
        account_name,
        account_type,
        asset_type,
        stock_symbol,
        user_id
    )
    VALUES ($1, 'LIABILITY', 'STOCK', $2, $3)
    ON CONFLICT (user_id, stock_symbol)
    WHERE user_id IS NOT NULL
      AND stock_symbol IS NOT NULL
      AND account_type = 'LIABILITY'
      AND asset_type = 'STOCK'
    DO NOTHING
    RETURNING id
`, accountName, reward.StockSymbol, reward.UserID).Scan(&userHoldingsAccountID)

		if errors.Is(err, sql.ErrNoRows) {
			err = tx.QueryRowContext(ctx, `
        SELECT id
        FROM ledger_accounts
        WHERE user_id = $1
          AND stock_symbol = $2
          AND account_type = 'LIABILITY'
          AND asset_type = 'STOCK'
    `, reward.UserID, reward.StockSymbol).Scan(&userHoldingsAccountID)
		}

		if err != nil {
			return fmt.Errorf("failed to create or find user holdings account: %w", err)
		}
	}

	var bankAccountID int64

	err = tx.QueryRowContext(ctx, `SELECT id FROM ledger_accounts WHERE account_type = 'ASSET' AND asset_type = 'INR' AND stock_symbol IS NULL LIMIT 1`).Scan(&bankAccountID)
	if err != nil {
		return fmt.Errorf("failed to find bank account: %w", err)
	}

	var brokerageAccountID int64
	err = tx.QueryRowContext(ctx, `
    SELECT id
    FROM ledger_accounts
    WHERE account_name = 'Brokerage Expense'
      AND account_type = 'EXPENSE'
      AND asset_type = 'INR'
`).Scan(&brokerageAccountID)
	if err != nil {
		return fmt.Errorf("failed to find brokerage expense account: %w", err)
	}

	var sttAccountID int64
	err = tx.QueryRowContext(ctx, `
    SELECT id
    FROM ledger_accounts
    WHERE account_name = 'STT Expense'
      AND account_type = 'EXPENSE'
      AND asset_type = 'INR'
`).Scan(&sttAccountID)
	if err != nil {
		return fmt.Errorf("failed to find STT expense account: %w", err)
	}

	var gstAccountID int64
	err = tx.QueryRowContext(ctx, `
    SELECT id
    FROM ledger_accounts
    WHERE account_name = 'GST Expense'
      AND account_type = 'EXPENSE'
      AND asset_type = 'INR'
`).Scan(&gstAccountID)
	if err != nil {
		return fmt.Errorf("failed to find GST expense account: %w", err)
	}

	var transactionID int64

	err = tx.QueryRowContext(ctx, `INSERT INTO ledger_transactions (transaction_type,reward_event_id,description) VALUES ($1, $2, $3) RETURNING id`, "STOCK_PURCHASE", reward.ID,
		fmt.Sprintf("Purchased %v shares of %s", reward.Quantity, reward.StockSymbol)).Scan(&transactionID)

	if err != nil {
		return fmt.Errorf("failed to create ledger transaction: %w", err)
	}

	quantity := float64(reward.Quantity)

	err = insertLedgerEntry(ctx, tx, &domain.LedgerEntry{
		TransactionID: transactionID,
		AccountID:     stockAccountID,
		EntryType:     "DEBIT",
		StockQuantity: &quantity,
	})

	if err != nil {
		return fmt.Errorf("failed to create stock inventory purchase entry: %w", err)
	}

	var allocationTransactionID int64

	err = tx.QueryRowContext(ctx, `
    INSERT INTO ledger_transactions
        (transaction_type, reward_event_id, description)
    VALUES ($1, $2, $3)
    RETURNING id
`,
		"REWARD_ALLOCATION",
		reward.ID,
		fmt.Sprintf("Allocated %v shares of %s to user %d",
			reward.Quantity, reward.StockSymbol, reward.UserID),
	).Scan(&allocationTransactionID)

	if err != nil {
		return fmt.Errorf("failed to create reward allocation transaction: %w", err)
	}

	err = insertLedgerEntry(ctx, tx, &domain.LedgerEntry{
		TransactionID: allocationTransactionID,
		AccountID:     stockAccountID,
		EntryType:     "CREDIT",
		StockQuantity: &quantity,
	})
	if err != nil {
		return fmt.Errorf("failed to create stock inventory allocation entry: %w", err)
	}

	err = insertLedgerEntry(ctx, tx, &domain.LedgerEntry{
		TransactionID: allocationTransactionID,
		AccountID:     userHoldingsAccountID,
		EntryType:     "CREDIT",
		StockQuantity: &quantity,
	})
	if err != nil {
		return fmt.Errorf("failed to create user holdings entry: %w", err)
	}

	purchaseAmount := purchaseCost

	err = insertLedgerEntry(ctx, tx, &domain.LedgerEntry{
		TransactionID: transactionID,
		AccountID:     bankAccountID,
		EntryType:     "CREDIT",
		AmountINR:     &purchaseAmount,
	})

	if err != nil {
		return fmt.Errorf("failed to create bank account entry: %w", err)
	}
	var feeTransactionID int64

	err = tx.QueryRowContext(ctx, `
    INSERT INTO ledger_transactions (
        transaction_type,
        reward_event_id,
        description
    )
    VALUES ('FEE_PAYMENT', $1, $2)
    RETURNING id
`, reward.ID, "Fees for stock reward purchase").Scan(&feeTransactionID)

	if err != nil {
		return fmt.Errorf("failed to create fee payment transaction: %w", err)
	}

	brokerageAmount := feeBreakdown.Brokerage

	err = insertLedgerEntry(ctx, tx, &domain.LedgerEntry{
		TransactionID: feeTransactionID,
		AccountID:     brokerageAccountID,
		EntryType:     "DEBIT",
		AmountINR:     &brokerageAmount,
	})
	if err != nil {
		return fmt.Errorf("failed to create brokerage expense entry: %w", err)
	}

	sttAmount := feeBreakdown.STT

	err = insertLedgerEntry(ctx, tx, &domain.LedgerEntry{
		TransactionID: feeTransactionID,
		AccountID:     sttAccountID,
		EntryType:     "DEBIT",
		AmountINR:     &sttAmount,
	})
	if err != nil {
		return fmt.Errorf("failed to create STT expense entry: %w", err)
	}

	gstAmount := feeBreakdown.GST

	err = insertLedgerEntry(ctx, tx, &domain.LedgerEntry{
		TransactionID: feeTransactionID,
		AccountID:     gstAccountID,
		EntryType:     "DEBIT",
		AmountINR:     &gstAmount,
	})
	if err != nil {
		return fmt.Errorf("failed to create GST expense entry: %w", err)
	}

	totalFeeAmount := feeBreakdown.TotalFees

	err = insertLedgerEntry(ctx, tx, &domain.LedgerEntry{
		TransactionID: feeTransactionID,
		AccountID:     bankAccountID,
		EntryType:     "CREDIT",
		AmountINR:     &totalFeeAmount,
	})

	if err != nil {
		return fmt.Errorf("failed to create fee payment bank entry: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit reward transaction: %w", err)
	}

	return nil
}

func (r *RewardRepository) GetTodayByUserID(ctx context.Context, userID int64) ([]domain.TodayStock, error) {

	query := `
        SELECT
            stock_symbol,
            SUM(quantity) AS total_quantity
        FROM reward_events
        WHERE user_id = $1
          AND rewarded_at >= CURRENT_DATE
          AND rewarded_at < CURRENT_DATE + INTERVAL '1 day'
        GROUP BY stock_symbol
        ORDER BY stock_symbol
    `

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch today's stocks: %w", err)
	}
	defer rows.Close()

	var stocks []domain.TodayStock

	for rows.Next() {
		var stock domain.TodayStock

		if err := rows.Scan(
			&stock.StockSymbol,
			&stock.Quantity,
		); err != nil {
			return nil, fmt.Errorf("failed to scan today's stock: %w", err)
		}

		stocks = append(stocks, stock)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate today's stocks: %w", err)
	}

	return stocks, nil
}

func (r *RewardRepository) GetHistoricalINRByUserID(ctx context.Context, userID int64) ([]domain.HistoricalINR, error) {

	query := `
        SELECT
            DATE(rewarded_at) AS reward_date,
            SUM(quantity * stock_price_inr) AS historical_value_inr
        FROM reward_events
        WHERE user_id = $1
          AND rewarded_at < CURRENT_DATE
        GROUP BY DATE(rewarded_at)
        ORDER BY reward_date DESC
    `

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get historical INR values: %w", err)
	}
	defer rows.Close()

	var history []domain.HistoricalINR

	for rows.Next() {
		var item domain.HistoricalINR

		if err := rows.Scan(
			&item.Date,
			&item.HistoricalValueINR,
		); err != nil {
			return nil, fmt.Errorf("failed to scan historical INR value: %w", err)
		}

		history = append(history, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate historical INR values: %w", err)
	}

	return history, nil
}

func (r *RewardRepository) GetTodayRewardsByUserID(ctx context.Context, userID int64) ([]domain.StatsTodayReward, error) {
	stocks, err := r.GetTodayByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	rewards := make([]domain.StatsTodayReward, 0, len(stocks))

	for _, stock := range stocks {
		rewards = append(rewards, domain.StatsTodayReward{
			StockSymbol:   stock.StockSymbol,
			TotalQuantity: stock.Quantity,
		})
	}

	return rewards, nil
}
