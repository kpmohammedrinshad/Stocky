package domain

type PortfolioHolding struct {
	StockSymbol     string  `json:"stock_symbol"`
	Quantity        float64 `json:"quantity"`
	CurrentValueINR float64 `json:"current_value_inr"`
}
