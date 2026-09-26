package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"api.foreverlire.pro/internal/auth/model"
)

var (
	ErrActivationNotVerified = errors.New("activation not verified")
	ErrActivationExpired     = errors.New("activation expired")
)

type ExchangeActivationResult struct {
	AccessToken  string
	RefreshToken string
	TokenType    string
	ExpiresIn    int64
}

func (s *Service) ExchangeActivation(
	ctx context.Context,
	exchangeToken string,
) (*ExchangeActivationResult, error) {
	exchangeToken = strings.TrimSpace(
		exchangeToken,
	)

	if exchangeToken == "" {
		return nil, ErrInvalidExchangeToken
	}

	var (
		accessToken  string
		refreshToken string
	)

	err := s.transactor.WithinTransaction(
		ctx,
		func(ctx context.Context) error {
			activation, err :=
				s.activations.FindByExchangeTokenHash(
					ctx,
					HashToken(exchangeToken),
				)

			if errors.Is(
				err,
				model.ErrActivationNotFound,
			) {
				return ErrInvalidExchangeToken
			}

			if err != nil {
				return fmt.Errorf(
					"find activation: %w",
					err,
				)
			}

			if activation.ConsumedAt != nil {
				return ErrInvalidExchangeToken
			}

			if !activation.ExpiresAt.After(
				time.Now().UTC(),
			) {
				return ErrActivationExpired
			}

			if activation.VerifiedAt == nil {
				return ErrActivationNotVerified
			}

			targetUser, err := s.users.FindByID(
				ctx,
				activation.UserID,
			)
			if err != nil {
				return fmt.Errorf(
					"find activation user: %w",
					err,
				)
			}

			if targetUser.Status != model.StatusActive {
				return ErrInvalidExchangeToken
			}

			refreshToken, err = GenerateToken()
			if err != nil {
				return fmt.Errorf(
					"generate refresh token: %w",
					err,
				)
			}

			refreshExpiresAt :=
				time.Now().
					UTC().
					Add(
						model.RefreshTokenLifetime,
					)

			_, err = s.refreshTokens.Create(
				ctx,
				model.CreateRefreshTokenParams{
					UserID: targetUser.ID,
					TokenHash: HashToken(
						refreshToken,
					),
					ExpiresAt: refreshExpiresAt,
				},
			)
			if err != nil {
				return fmt.Errorf(
					"create refresh token: %w",
					err,
				)
			}

			if err := s.activations.MarkConsumed(
				ctx,
				activation.ID,
			); err != nil {
				return fmt.Errorf(
					"consume activation: %w",
					err,
				)
			}

			accessToken, err =
				s.accessTokens.Generate(
					targetUser.ID,
				)
			if err != nil {
				return fmt.Errorf(
					"generate access token: %w",
					err,
				)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return &ExchangeActivationResult{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    AccessTokenExpiresIn(),
	}, nil
}
