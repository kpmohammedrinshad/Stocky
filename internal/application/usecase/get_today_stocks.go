package usecase

import (
	"context"
	"fmt"

	"stocky/internal/application/ports"
	"stocky/internal/domain"
)

type GetTodayStocksUseCase struct {
	rewardRepo ports.RewardRepository
	userRepo   ports.UserRepository
}

func NewGetTodayStocksUseCase(rewardRepo ports.RewardRepository, userRepo ports.UserRepository) *GetTodayStocksUseCase {
	return &GetTodayStocksUseCase{
		rewardRepo: rewardRepo,
		userRepo:   userRepo,
	}
}

func (uc *GetTodayStocksUseCase) Execute(ctx context.Context, userID int64) ([]domain.TodayStock, error) {
	if err := validateUserExists(ctx, uc.userRepo, userID); err != nil {
		return nil, err
	}

	stocks, err := uc.rewardRepo.GetTodayByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve today's stocks: %w", err)
	}

	if stocks == nil {
		stocks = []domain.TodayStock{}
	}

	return stocks, nil
}
