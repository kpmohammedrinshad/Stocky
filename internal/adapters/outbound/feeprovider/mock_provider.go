package feeprovider

import (
	"context"
	"errors"

	"stocky/internal/domain"
)

type MockProvider struct{}

func NewMockProvider() *MockProvider {
	return &MockProvider{}
}

func (p *MockProvider) CalculateFees(ctx context.Context, purchaseValue float64) (*domain.FeeBreakdown, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if purchaseValue <= 0 {
		return nil, errors.New("purchase value must be greater than zero")
	}

	brokerage := purchaseValue * 0.001
	stt := purchaseValue * 0.00025
	gst := brokerage * 0.18

	totalFees := brokerage + stt + gst

	return &domain.FeeBreakdown{
		Brokerage: brokerage,
		STT:       stt,
		GST:       gst,
		TotalFees: totalFees,
	}, nil
}
