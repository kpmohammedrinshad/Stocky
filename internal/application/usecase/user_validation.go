package usecase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"stocky/internal/application"
	"stocky/internal/application/ports"
)

func validateUserExists(ctx context.Context, userRepo ports.UserRepository, userID int64) error {
	_, err := userRepo.GetByID(ctx, userID)

	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: user not found", application.ErrNotFound)
	}

	if err != nil {
		return fmt.Errorf("failed to retrieve user: %w", err)
	}

	return nil
}
