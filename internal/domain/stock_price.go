package domain

import "time"

type StockPrice struct {
	ID          int64     `json:"id"`
	StockSymbol string    `json:"stock_symbol"`
	PriceINR    float64   `json:"price_inr"`
	FetchedAt   time.Time `json:"fetched_at"`
	CreatedAt   time.Time `json:"created_at"`
}
