package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"api.foreverlire.pro/internal/auth/model"
)

func (s *Service) Logout(
	ctx context.Context,
	rawToken string,
) error {
	rawToken = strings.TrimSpace(rawToken)

	if rawToken == "" {
		return nil
	}

	refreshToken, err :=
		s.refreshTokens.FindByTokenHash(
			ctx,
			HashToken(rawToken),
		)

	if errors.Is(
		err,
		model.ErrRefreshTokenNotFound,
	) {
		return nil
	}

	if err != nil {
		return fmt.Errorf(
			"find refresh token: %w",
			err,
		)
	}

	if refreshToken.RevokedAt != nil {
		return nil
	}

	if err := s.refreshTokens.Revoke(
		ctx,
		refreshToken.ID,
	); err != nil {
		if errors.Is(
			err,
			model.ErrRefreshTokenNotFound,
		) {
			return nil
		}

		return fmt.Errorf(
			"revoke refresh token: %w",
			err,
		)
	}

	return nil
}
