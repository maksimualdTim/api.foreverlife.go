package service

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"api.foreverlire.pro/internal/auth/model"
)

func TestService_StartTelegramActivation_Success(
	t *testing.T,
) {
	t.Parallel()

	const (
		activationID   = int64(10)
		telegramUserID = int64(123456789)
	)

	token := "telegram-activation-token"

	var (
		receivedHash        []byte
		boundActivationID   int64
		boundTelegramUserID int64
	)

	activations := &fakeActivationRepository{
		findByTelegramTokenHashFn: func(
			ctx context.Context,
			hash []byte,
		) (*model.TelegramActivation, error) {
			receivedHash = hash

			return &model.TelegramActivation{
				ID:     activationID,
				UserID: 101,
				ExpiresAt: time.Now().
					UTC().
					Add(10 * time.Minute),
			}, nil
		},

		bindTelegramUserFn: func(
			ctx context.Context,
			id int64,
			userID int64,
		) error {
			boundActivationID = id
			boundTelegramUserID = userID

			return nil
		},
	}

	service := newTestService(
		testServiceDeps{
			activations: activations,
		},
	)

	err := service.StartTelegramActivation(
		context.Background(),
		StartTelegramActivationInput{
			Token:          token,
			TelegramUserID: telegramUserID,
		},
	)
	if err != nil {
		t.Fatalf(
			"Startmodel.TelegramActivation() error = %v",
			err,
		)
	}

	if !bytes.Equal(
		receivedHash,
		HashToken(token),
	) {
		t.Error(
			"expected telegram token to be hashed",
		)
	}

	if boundActivationID != activationID {
		t.Errorf(
			"expected activation id %d, got %d",
			activationID,
			boundActivationID,
		)
	}

	if boundTelegramUserID != telegramUserID {
		t.Errorf(
			"expected telegram user id %d, got %d",
			telegramUserID,
			boundTelegramUserID,
		)
	}
}
func TestService_StartTelegramActivation_Expired(
	t *testing.T,
) {
	t.Parallel()

	activations := &fakeActivationRepository{
		findByTelegramTokenHashFn: func(
			ctx context.Context,
			hash []byte,
		) (*model.TelegramActivation, error) {
			return &model.TelegramActivation{
				ID:     10,
				UserID: 101,
				ExpiresAt: time.Now().
					UTC().
					Add(-time.Minute),
			}, nil
		},
	}

	service := newTestService(
		testServiceDeps{
			activations: activations,
		},
	)

	err := service.StartTelegramActivation(
		context.Background(),
		StartTelegramActivationInput{
			Token:          "token",
			TelegramUserID: 123456,
		},
	)

	if !errors.Is(
		err,
		model.ErrActivationNotFound,
	) {
		t.Fatalf(
			"expected ErrActivationNotFound, got %v",
			err,
		)
	}
}
func TestService_VerifyTelegramContact_Success(
	t *testing.T,
) {
	t.Parallel()

	const (
		activationID   = int64(10)
		userID         = int64(101)
		telegramUserID = int64(123456789)
	)

	username := "john_doe"

	var (
		activatedUserID         int64
		activatedTelegramUserID int64
		activatedUsername       *string
		verifiedActivationID    int64
	)

	users := &fakeUserRepository{
		findByIDFn: func(
			ctx context.Context,
			id int64,
		) (*model.User, error) {
			if id != userID {
				t.Fatalf(
					"expected user id %d, got %d",
					userID,
					id,
				)
			}

			return &model.User{
				ID:     userID,
				Phone:  "+998901234567",
				Status: model.StatusPending,
			}, nil
		},

		activateTelegramFn: func(
			ctx context.Context,
			id int64,
			tgUserID int64,
			tgUsername *string,
		) error {
			activatedUserID = id
			activatedTelegramUserID = tgUserID
			activatedUsername = tgUsername

			return nil
		},
	}

	activations := &fakeActivationRepository{
		findPendingByTelegramUserIDFn: func(
			ctx context.Context,
			id int64,
		) (*model.TelegramActivation, error) {
			if id != telegramUserID {
				t.Fatalf(
					"expected telegram user id %d, got %d",
					telegramUserID,
					id,
				)
			}

			return &model.TelegramActivation{
				ID:     activationID,
				UserID: userID,
				ExpiresAt: time.Now().
					UTC().
					Add(10 * time.Minute),
			}, nil
		},

		markVerifiedFn: func(
			ctx context.Context,
			id int64,
		) error {
			verifiedActivationID = id

			return nil
		},
	}

	transactor := &fakeTransactor{}

	service := newTestService(
		testServiceDeps{
			users:       users,
			activations: activations,
			transactor:  transactor,
		},
	)

	err := service.VerifyTelegramContact(
		context.Background(),
		VerifyTelegramContactInput{
			TelegramUserID: telegramUserID,
			Phone:          "+998 90 123 45 67",
			Username:       &username,
		},
	)
	if err != nil {
		t.Fatalf(
			"VerifyTelegramContact() error = %v",
			err,
		)
	}

	if !transactor.called {
		t.Fatal(
			"expected transaction to be used",
		)
	}

	if activatedUserID != userID {
		t.Errorf(
			"expected activated user %d, got %d",
			userID,
			activatedUserID,
		)
	}

	if activatedTelegramUserID != telegramUserID {
		t.Errorf(
			"expected telegram user %d, got %d",
			telegramUserID,
			activatedTelegramUserID,
		)
	}

	if activatedUsername == nil ||
		*activatedUsername != username {
		t.Errorf(
			"expected telegram username %q",
			username,
		)
	}

	if verifiedActivationID != activationID {
		t.Errorf(
			"expected verified activation %d, got %d",
			activationID,
			verifiedActivationID,
		)
	}
}
func TestService_VerifyTelegramContact_PhoneMismatch(
	t *testing.T,
) {
	t.Parallel()

	const (
		userID         = int64(101)
		telegramUserID = int64(123456789)
	)

	users := &fakeUserRepository{
		findByIDFn: func(
			ctx context.Context,
			id int64,
		) (*model.User, error) {
			return &model.User{
				ID:     userID,
				Phone:  "+998901234567",
				Status: model.StatusPending,
			}, nil
		},
	}

	activations := &fakeActivationRepository{
		findPendingByTelegramUserIDFn: func(
			ctx context.Context,
			id int64,
		) (*model.TelegramActivation, error) {
			return &model.TelegramActivation{
				ID:     10,
				UserID: userID,
			}, nil
		},
	}

	service := newTestService(
		testServiceDeps{
			users:       users,
			activations: activations,
		},
	)

	err := service.VerifyTelegramContact(
		context.Background(),
		VerifyTelegramContactInput{
			TelegramUserID: telegramUserID,
			Phone:          "+998911111111",
		},
	)

	if !errors.Is(
		err,
		ErrTelegramPhoneMismatch,
	) {
		t.Fatalf(
			"expected ErrTelegramPhoneMismatch, got %v",
			err,
		)
	}
}
