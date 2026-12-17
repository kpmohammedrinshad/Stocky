package usecase

import (
	"context"
	"stocky/internal/application/ports"
	"stocky/internal/domain"
)

type GetStatsUseCase struct {
	rewardRepo ports.RewardRepository
	ledgerRepo ports.LedgerRepository
	userRepo   ports.UserRepository
}

func NewGetStatsUseCase(rewardRepo ports.RewardRepository, ledgerRepo ports.LedgerRepository, userRepo ports.UserRepository) *GetStatsUseCase {
	return &GetStatsUseCase{
		rewardRepo: rewardRepo,
		ledgerRepo: ledgerRepo,
		userRepo:   userRepo,
	}
}

func (uc *GetStatsUseCase) Execute(ctx context.Context, userID int64) (*domain.UserStats, error) {
	if err := validateUserExists(ctx, uc.userRepo, userID); err != nil {
		return nil, err
	}

	todayRewards, err := uc.rewardRepo.GetTodayRewardsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	portfolioValue, err := uc.ledgerRepo.GetPortfolioValueByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &domain.UserStats{
		TodayRewards:      todayRewards,
		PortfolioValueINR: portfolioValue,
	}, nil
}
