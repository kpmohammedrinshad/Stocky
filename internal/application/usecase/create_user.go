package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"stocky/internal/application"
	"stocky/internal/application/ports"
	"stocky/internal/domain"
)

type CreateUserUseCase struct {
	userRepo ports.UserRepository
}

func NewCreateUserUseCase(userRepo ports.UserRepository) *CreateUserUseCase {
	return &CreateUserUseCase{
		userRepo: userRepo,
	}
}

func (uc *CreateUserUseCase) Execute(ctx context.Context, user *domain.User) (*domain.User, error) {

	if user == nil {
		return nil, errors.New("user cannot be nil")
	}

	user.Name = strings.TrimSpace(user.Name)
	user.Email = strings.TrimSpace(user.Email)
	user.PhoneNumber = strings.TrimSpace(user.PhoneNumber)

	if user.Name == "" {
		return nil, fmt.Errorf("%w: name is required", application.ErrValidation)
	}

	if user.Email == "" {
		return nil, fmt.Errorf("%w: email is required", application.ErrValidation)
	}
	if user.PhoneNumber == "" {
		return nil, fmt.Errorf("%w: phone number is required", application.ErrValidation)
	}

	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}
