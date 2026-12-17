package usecase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"stocky/internal/application"
	"stocky/internal/application/ports"
	"stocky/internal/domain"

	"github.com/google/uuid"
)

type CreateRewardUseCase struct {
	userRepo       ports.UserRepository
	rewardRepo     ports.RewardRepository
	priceProvider  ports.PriceProvider
	stockPriceRepo ports.StockPriceRepository
	feeProvider    ports.FeeProvider
}

func NewCreateRewardUseCase(userRepo ports.UserRepository, rewardRepo ports.RewardRepository, priceProvider ports.PriceProvider, stockPriceRepo ports.StockPriceRepository, feeProvider ports.FeeProvider) *CreateRewardUseCase {
	return &CreateRewardUseCase{
		userRepo:       userRepo,
		rewardRepo:     rewardRepo,
		priceProvider:  priceProvider,
		stockPriceRepo: stockPriceRepo,
		feeProvider:    feeProvider,
	}
}

func (uc *CreateRewardUseCase) Execute(ctx context.Context, reward *domain.Reward) (*domain.Reward, error) {
	if reward == nil {
		return nil, fmt.Errorf("%w: reward cannot be nil", application.ErrValidation)
	}
	if reward.UserID <= 0 {
		return nil, fmt.Errorf("%w: valid user ID is required", application.ErrValidation)
	}

	if err := validateUserExists(ctx, uc.userRepo, reward.UserID); err != nil {
		return nil, err
	}

	reward.StockSymbol = strings.ToUpper(strings.TrimSpace(reward.StockSymbol))
	reward.RewardReason = strings.ToUpper(strings.TrimSpace(reward.RewardReason))

	if reward.StockSymbol == "" {
		return nil, fmt.Errorf("%w: stock symbol is required", application.ErrValidation)
	}
	if reward.Quantity <= 0 {
		return nil, fmt.Errorf("%w: quantity must be greater than zero", application.ErrValidation)
	}
	if reward.RewardReason == "" {
		return nil, fmt.Errorf("%w: reward reason is required", application.ErrValidation)
	}

	if reward.IdempotencyKey == uuid.Nil {
		reward.IdempotencyKey = uuid.New()
	}

	stockPrice, err := uc.stockPriceRepo.GetLatestBySymbol(ctx, reward.StockSymbol)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("failed to retrieve saved stock price: %w", err)
	}

	if errors.Is(err, sql.ErrNoRows) || time.Since(stockPrice.FetchedAt) >= time.Hour {
		stockPrice, err = uc.priceProvider.GetPrice(ctx, reward.StockSymbol)
		if err != nil {
			return nil, fmt.Errorf("failed to retrieve stock price: %w", err)
		}
		if stockPrice == nil || stockPrice.PriceINR <= 0 {
			return nil, fmt.Errorf("invalid stock price returned for symbol %s", reward.StockSymbol)
		}
		if err := uc.stockPriceRepo.Create(ctx, stockPrice); err != nil {
			return nil, fmt.Errorf("failed to save stock price: %w", err)
		}
	}

	purchaseCost := reward.Quantity * stockPrice.PriceINR
	reward.StockPriceINR = stockPrice.PriceINR

	feeBreakdown, err := uc.feeProvider.CalculateFees(ctx, purchaseCost)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate fees: %w", err)
	}

	reward.RewardedAt = time.Now()

	if err := uc.rewardRepo.Create(ctx, reward, stockPrice, purchaseCost, feeBreakdown); err != nil {
		return nil, err
	}

	return reward, nil
}
