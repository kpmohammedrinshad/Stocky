package usecase

import (
	"context"
	"fmt"

	"stocky/internal/application/ports"
	"stocky/internal/domain"
)

type GetHistoricalINRUseCase struct {
	rewardRepo ports.RewardRepository
	userRepo   ports.UserRepository
}

func NewGetHistoricalINRUseCase(rewardRepo ports.RewardRepository, userRepo ports.UserRepository) *GetHistoricalINRUseCase {
	return &GetHistoricalINRUseCase{
		rewardRepo: rewardRepo,
		userRepo:   userRepo,
	}
}

func (uc *GetHistoricalINRUseCase) Execute(ctx context.Context, userID int64) ([]domain.HistoricalINR, error) {
	if err := validateUserExists(ctx, uc.userRepo, userID); err != nil {
		return nil, err
	}

	history, err := uc.rewardRepo.GetHistoricalINRByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve historical INR: %w", err)
	}

	if history == nil {
		history = []domain.HistoricalINR{}
	}

	return history, nil
}
