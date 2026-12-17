package ports

import (
	"context"

	"stocky/internal/domain"
)

type RewardRepository interface {
	Create(ctx context.Context, reward *domain.Reward, stockPrice *domain.StockPrice, purchaseCost float64, feeBreakdown *domain.FeeBreakdown) error
	GetTodayByUserID(ctx context.Context, userID int64) ([]domain.TodayStock, error)
	GetHistoricalINRByUserID(ctx context.Context, userID int64) ([]domain.HistoricalINR, error)
	GetTodayRewardsByUserID(ctx context.Context, userID int64) ([]domain.StatsTodayReward, error)
}
