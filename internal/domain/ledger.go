package domain

import "time"

type LedgerAccount struct {
	ID          int64     `json:"id"`
	AccountName string    `json:"account_name"`
	AccountType string    `json:"account_type"`
	AssetType   string    `json:"asset_type"`
	StockSymbol *string   `json:"stock_symbol,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type LedgerTransaction struct {
	ID              int64     `json:"id"`
	TransactionType string    `json:"transaction_type"`
	RewardEventID   *int64    `json:"reward_event_id,omitempty"`
	Description     string    `json:"description"`
	CreatedAt       time.Time `json:"created_at"`
}

type LedgerEntry struct {
	ID            int64     `json:"id"`
	TransactionID int64     `json:"transaction_id"`
	AccountID     int64     `json:"account_id"`
	EntryType     string    `json:"entry_type"`
	AmountINR     *float64  `json:"amount_inr,omitempty"`
	StockQuantity *float64  `json:"stock_quantity,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}
