package domain

import (
	"time"

	"github.com/google/uuid"
)

type Reward struct {
	ID             int64     `json:"id"`
	UserID         int64     `json:"user_id"`
	StockSymbol    string    `json:"stock_symbol"`
	Quantity       float64   `json:"quantity"`
	StockPriceINR  float64   `json:"stock_price_inr"`
	RewardReason   string    `json:"reward_reason"`
	IdempotencyKey uuid.UUID `json:"idempotency_key"`
	RewardedAt     time.Time `json:"rewarded_at"`
	CreatedAt      time.Time `json:"created_at"`
}

type TodayStock struct {
	StockSymbol string  `json:"stock_symbol"`
	Quantity    float64 `json:"quantity"`
}

type HistoricalINR struct {
	Date               time.Time `json:"date"`
	HistoricalValueINR float64   `json:"historical_value_inr"`
}
