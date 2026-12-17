package usecase

import (
	"context"
	"fmt"

	"stocky/internal/application/ports"
	"stocky/internal/domain"
)

type GetPortfolioUseCase struct {
	ledgerRepo ports.LedgerRepository
	userRepo   ports.UserRepository
}

func NewGetPortfolioUseCase(ledgerRepo ports.LedgerRepository, userRepo ports.UserRepository) *GetPortfolioUseCase {
	return &GetPortfolioUseCase{ledgerRepo: ledgerRepo, userRepo: userRepo}
}

func (uc *GetPortfolioUseCase) Execute(ctx context.Context, userID int64) ([]domain.PortfolioHolding, error) {
	if err := validateUserExists(ctx, uc.userRepo, userID); err != nil {
		return nil, err
	}

	holdings, err := uc.ledgerRepo.GetPortfolioByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve portfolio: %w", err)
	}

	return holdings, nil
}
