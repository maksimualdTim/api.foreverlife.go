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

	password := input.Password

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

	verification, err := s.verifyUserPassword(
		password,
		targetUser.PasswordHash,
	)
	if err != nil {
		return nil, err
	}

	if !verification.Valid {
		return nil, ErrInvalidCredentials
	}

	lifetime := model.RefreshTokenLifetime

	if input.Remember {
		lifetime = 365 * 24 * time.Hour
	}

	var (
		result          *TokenPair
		newPasswordHash string
	)

	if verification.NeedsRehash {
		newPasswordHash, err = HashPassword(password)
		if err != nil {
			return nil, fmt.Errorf(
				"rehash legacy password: %w",
				err,
			)
		}
	}

	err = s.transactor.WithinTransaction(
		ctx,
		func(ctx context.Context) error {
			if verification.NeedsRehash {
				if err := s.users.UpdatePasswordHash(
					ctx,
					targetUser.ID,
					newPasswordHash,
				); err != nil {
					return fmt.Errorf(
						"upgrade legacy password hash: %w",
						err,
					)
				}
			}

			result, err = s.createTokenPair(
				ctx,
				targetUser.ID,
				lifetime,
			)
			if err != nil {
				return fmt.Errorf(
					"create token pair: %w",
					err,
				)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return result, nil
}
