package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"api.foreverlire.pro/internal/auth/model"
)

var ErrInvalidExchangeToken = errors.New("invalid exchange token")

func (s *Service) ActivationStatus(
	ctx context.Context,
	exchangeToken string,
) (model.ActivationStatus, error) {
	exchangeToken = strings.TrimSpace(
		exchangeToken,
	)

	if exchangeToken == "" {
		return "", ErrInvalidExchangeToken
	}

	activation, err :=
		s.activations.FindByExchangeTokenHash(
			ctx,
			HashToken(exchangeToken),
		)

	if errors.Is(
		err,
		model.ErrActivationNotFound,
	) {
		return "", ErrInvalidExchangeToken
	}

	if err != nil {
		return "", fmt.Errorf(
			"find activation status: %w",
			err,
		)
	}

	if activation.ConsumedAt != nil {
		return "", ErrInvalidExchangeToken
	}

	if !activation.ExpiresAt.After(
		time.Now().UTC(),
	) {
		return model.ActivationStatusExpired, nil
	}

	if activation.VerifiedAt != nil {
		return model.ActivationStatusVerified, nil
	}

	return model.ActivationStatusPending, nil
}
