package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"api.foreverlire.pro/internal/auth/model"
	"api.foreverlire.pro/internal/auth/phone"
)

var ErrInvalidCredentials = errors.New(
	"invalid credentials",
)

type LoginInput struct {
	Phone    string
	Password string
	Remember bool
}

func (s *Service) Login(
	ctx context.Context,
	input LoginInput,
) (*TokenPair, error) {
	normalizedPhone, err := phone.Normalize(
		input.Phone,
		s.defaultPhoneRegion,
	)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if strings.TrimSpace(input.Password) == "" {
		return nil, ErrInvalidCredentials
	}

	targetUser, err := s.users.FindByPhone(
		ctx,
		normalizedPhone,
	)

	if errors.Is(err, model.ErrUserNotFound) {
		return nil, ErrInvalidCredentials
	}

	if err != nil {
		return nil, fmt.Errorf(
			"find user by phone: %w",
			err,
		)
	}

	if targetUser.Status != model.StatusActive {
		return nil, ErrInvalidCredentials
	}

	ok, err := VerifyPassword(
		input.Password,
		targetUser.PasswordHash,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"verify password: %w",
			err,
		)
	}

	if !ok {
		return nil, ErrInvalidCredentials
	}
	lifetime := model.RefreshTokenLifetime
	if input.Remember {
		lifetime = 365 * 24 * time.Hour // if remember then token valid for year
	}

	var result *TokenPair

	err = s.transactor.WithinTransaction(
		ctx,
		func(ctx context.Context) error {
			result, err = s.createTokenPair(
				ctx,
				targetUser.ID,
				lifetime,
			)

			return err
		},
	)
	if err != nil {
		return nil, err
	}

	return result, nil
}
