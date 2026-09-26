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

var (
	ErrTelegramContactOwner  = errors.New("telegram contact owner mismatch")
	ErrTelegramPhoneMismatch = errors.New("telegram phone mismatch")
)

type StartTelegramActivationInput struct {
	Token          string
	TelegramUserID int64
}

type VerifyTelegramContactInput struct {
	TelegramUserID int64
	Phone          string
	Username       *string
}

func (s *Service) StartTelegramActivation(
	ctx context.Context,
	input StartTelegramActivationInput,
) error {
	input.Token = strings.TrimSpace(input.Token)

	if input.Token == "" ||
		input.TelegramUserID <= 0 {
		return model.ErrActivationNotFound
	}

	activation, err :=
		s.activations.FindByTelegramTokenHash(
			ctx,
			HashToken(input.Token),
		)

	if errors.Is(err, model.ErrActivationNotFound) {
		return model.ErrActivationNotFound
	}

	if err != nil {
		return fmt.Errorf(
			"find telegram activation: %w",
			err,
		)
	}

	if activation.VerifiedAt != nil ||
		activation.ConsumedAt != nil ||
		!activation.ExpiresAt.After(time.Now().UTC()) {
		return model.ErrActivationNotFound
	}

	if err := s.activations.BindTelegramUser(
		ctx,
		activation.ID,
		input.TelegramUserID,
	); err != nil {
		return fmt.Errorf(
			"bind telegram activation: %w",
			err,
		)
	}

	return nil
}

func (s *Service) VerifyTelegramContact(
	ctx context.Context,
	input VerifyTelegramContactInput,
) error {
	if input.TelegramUserID <= 0 {
		return model.ErrActivationNotFound
	}

	normalizedPhone, err := phone.Normalize(
		input.Phone,
		s.defaultPhoneRegion,
	)
	if err != nil {
		return ErrTelegramPhoneMismatch
	}

	return s.transactor.WithinTransaction(
		ctx,
		func(ctx context.Context) error {
			activation, err :=
				s.activations.FindPendingByTelegramUserID(
					ctx,
					input.TelegramUserID,
				)
			if errors.Is(
				err,
				model.ErrActivationNotFound,
			) {
				return model.ErrActivationNotFound
			}

			if err != nil {
				return fmt.Errorf(
					"find pending telegram activation: %w",
					err,
				)
			}

			targetUser, err := s.users.FindByID(
				ctx,
				activation.UserID,
			)
			if errors.Is(
				err,
				model.ErrUserNotFound,
			) {
				return model.ErrActivationNotFound
			}

			if err != nil {
				return fmt.Errorf(
					"find activation user: %w",
					err,
				)
			}

			if targetUser.Status != model.StatusPending {
				return model.ErrActivationNotFound
			}

			if targetUser.Phone != normalizedPhone {
				return ErrTelegramPhoneMismatch
			}

			if err := s.users.ActivateTelegram(
				ctx,
				targetUser.ID,
				input.TelegramUserID,
				input.Username,
			); err != nil {
				return fmt.Errorf(
					"activate telegram user: %w",
					err,
				)
			}

			if err := s.activations.MarkVerified(
				ctx,
				activation.ID,
			); err != nil {
				return fmt.Errorf(
					"mark activation verified: %w",
					err,
				)
			}

			return nil
		},
	)
}
