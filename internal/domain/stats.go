package domain

type UserStats struct {
	TodayRewards      []StatsTodayReward `json:"today_rewards"`
	PortfolioValueINR float64            `json:"portfolio_value_inr"`
}

type StatsTodayReward struct {
	StockSymbol   string  `json:"stock_symbol"`
	TotalQuantity float64 `json:"total_quantity"`
}
