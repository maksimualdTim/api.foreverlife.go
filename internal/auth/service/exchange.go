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

func (s *Service) ExchangeActivation(
	ctx context.Context,
	exchangeToken string,
) (*TokenPair, error) {
	exchangeToken = strings.TrimSpace(
		exchangeToken,
	)

	if exchangeToken == "" {
		return nil, ErrInvalidExchangeToken
	}
	var tokenPair *TokenPair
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

			if err := s.activations.MarkConsumed(
				ctx,
				activation.ID,
			); err != nil {
				return fmt.Errorf(
					"consume activation: %w",
					err,
				)
			}

			tokenPair, err = s.createTokenPair(ctx, activation.UserID, model.RefreshTokenLifetime)
			if err != nil {
				return err
			}
			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return tokenPair, nil
}
