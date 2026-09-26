package service

import (
	"context"
	"errors"
	"fmt"

	"api.foreverlire.pro/internal/auth/model"
)

var ErrUnauthorized = errors.New("unauthorized")

type Repository interface {
	FindByID(
		ctx context.Context,
		id int64,
	) (*model.User, error)
}

type userService struct {
	users Repository
}

func NewUserService(
	users Repository,
) *userService {
	return &userService{
		users: users,
	}
}

func (s *userService) Me(
	ctx context.Context,
	userID int64,
) (*model.User, error) {
	if userID <= 0 {
		return nil, ErrUnauthorized
	}

	targetUser, err := s.users.FindByID(
		ctx,
		userID,
	)

	if errors.Is(err, model.ErrUserNotFound) {
		return nil, model.ErrUserNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"find current user: %w",
			err,
		)
	}

	if targetUser.Status != model.StatusActive {
		return nil, ErrUnauthorized
	}

	return targetUser, nil
}
