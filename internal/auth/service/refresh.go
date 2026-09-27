package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"api.foreverlire.pro/internal/auth/model"
)

var ErrInvalidRefreshToken = errors.New(
	"invalid refresh token",
)

func (s *Service) Refresh(
	ctx context.Context,
	rawToken string,
) (*TokenPair, error) {
	rawToken = strings.TrimSpace(rawToken)

	if rawToken == "" {
		return nil, ErrInvalidRefreshToken
	}

	var result *TokenPair

	err := s.transactor.WithinTransaction(
		ctx,
		func(ctx context.Context) error {
			refreshToken, err :=
				s.refreshTokens.FindByTokenHash(
					ctx,
					HashToken(rawToken),
				)

			if errors.Is(
				err,
				model.ErrRefreshTokenNotFound,
			) {
				return ErrInvalidRefreshToken
			}

			if err != nil {
				return fmt.Errorf(
					"find refresh token: %w",
					err,
				)
			}

			if refreshToken.RevokedAt != nil {
				return ErrInvalidRefreshToken
			}

			if !refreshToken.ExpiresAt.After(
				time.Now().UTC(),
			) {
				return ErrInvalidRefreshToken
			}

			targetUser, err := s.users.FindByID(
				ctx,
				refreshToken.UserID,
			)

			if errors.Is(err, model.ErrUserNotFound) {
				return ErrInvalidRefreshToken
			}

			if err != nil {
				return fmt.Errorf(
					"find refresh token user: %w",
					err,
				)
			}

			if targetUser.Status != model.StatusActive {
				return ErrInvalidRefreshToken
			}

			// Rotate the refresh token.
			if err := s.refreshTokens.Delete(
				ctx,
				refreshToken.ID,
			); err != nil {
				return fmt.Errorf(
					"revoke old refresh token: %w",
					err,
				)
			}

			result, err = s.createTokenPair(
				ctx,
				targetUser.ID,
				model.RefreshTokenLifetime,
			)
			if err != nil {
				return err
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return result, nil
}
