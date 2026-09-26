package service

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"api.foreverlire.pro/internal/auth/model"
)

func TestService_Register_Success(
	t *testing.T,
) {
	t.Parallel()

	const (
		sponsorID = int64(100)
		userID    = int64(101)
		publicID  = "AB12CD34"
	)

	var (
		createdParams     model.CreateParams
		activationParams  model.CreateActivationParams
		setPublicIDUserID int64
		setPublicIDValue  string
	)

	users := &fakeUserRepository{
		findSponsorByIDFn: func(
			ctx context.Context,
			id int64,
		) (*model.User, error) {
			if id != sponsorID {
				t.Fatalf(
					"expected sponsor id %d, got %d",
					sponsorID,
					id,
				)
			}

			return &model.User{
				ID:     sponsorID,
				Status: model.StatusActive,
			}, nil
		},

		createFn: func(
			ctx context.Context,
			params model.CreateParams,
		) (*model.User, error) {
			createdParams = params

			return &model.User{
				ID:        userID,
				FirstName: params.FirstName,
				LastName:  params.LastName,
				Phone:     params.Phone,
				SponsorID: params.SponsorID,
				Status:    model.StatusPending,
			}, nil
		},

		setPublicIDFn: func(
			ctx context.Context,
			id int64,
			value string,
		) error {
			setPublicIDUserID = id
			setPublicIDValue = value

			return nil
		},
	}

	activations := &fakeActivationRepository{
		createFn: func(
			ctx context.Context,
			params model.CreateActivationParams,
		) (*model.TelegramActivation, error) {
			activationParams = params

			return &model.TelegramActivation{
				ID:        1,
				UserID:    params.UserID,
				ExpiresAt: params.ExpiresAt,
			}, nil
		},
	}

	transactor := &fakeTransactor{}

	publicIDs := &fakePublicIDGenerator{
		generateFn: func(
			id int64,
		) (string, error) {
			if id != userID {
				t.Fatalf(
					"expected user id %d, got %d",
					userID,
					id,
				)
			}

			return publicID, nil
		},
	}

	service := newTestService(
		testServiceDeps{
			users:       users,
			activations: activations,
			transactor:  transactor,
			publicIDs:   publicIDs,
		},
	)

	result, err := service.Register(
		context.Background(),
		RegisterInput{
			FirstName:            "  John  ",
			LastName:             "  Doe  ",
			Phone:                "+998 90 123 45 67",
			SponsorID:            sponsorID,
			Password:             "password123",
			PasswordConfirmation: "password123",
		},
	)
	if err != nil {
		t.Fatalf(
			"Register() error = %v",
			err,
		)
	}

	if !transactor.called {
		t.Fatal(
			"expected transaction to be used",
		)
	}

	if result.UserID != userID {
		t.Errorf(
			"expected user id %d, got %d",
			userID,
			result.UserID,
		)
	}

	if result.PublicID != publicID {
		t.Errorf(
			"expected public id %q, got %q",
			publicID,
			result.PublicID,
		)
	}

	if result.Status != model.StatusPending {
		t.Errorf(
			"expected pending status, got %q",
			result.Status,
		)
	}

	if createdParams.FirstName != "John" {
		t.Errorf(
			"expected trimmed first name, got %q",
			createdParams.FirstName,
		)
	}

	if createdParams.LastName != "Doe" {
		t.Errorf(
			"expected trimmed last name, got %q",
			createdParams.LastName,
		)
	}

	if createdParams.Phone != "+998901234567" {
		t.Errorf(
			"expected normalized phone, got %q",
			createdParams.Phone,
		)
	}

	if *createdParams.SponsorID != sponsorID {
		t.Errorf(
			"expected sponsor id %d, got %d",
			sponsorID,
			createdParams.SponsorID,
		)
	}

	if createdParams.PasswordHash == "" {
		t.Error(
			"expected password hash",
		)
	}

	if createdParams.PasswordHash == "password123" {
		t.Error(
			"password must not be stored as plain text",
		)
	}

	if setPublicIDUserID != userID {
		t.Errorf(
			"expected SetPublicID user %d, got %d",
			userID,
			setPublicIDUserID,
		)
	}

	if setPublicIDValue != publicID {
		t.Errorf(
			"expected SetPublicID %q, got %q",
			publicID,
			setPublicIDValue,
		)
	}

	if activationParams.UserID != userID {
		t.Errorf(
			"expected activation user id %d, got %d",
			userID,
			activationParams.UserID,
		)
	}

	if len(activationParams.TelegramTokenHash) != 32 {
		t.Errorf(
			"expected 32-byte telegram token hash, got %d",
			len(activationParams.TelegramTokenHash),
		)
	}

	if len(activationParams.ExchangeTokenHash) != 32 {
		t.Errorf(
			"expected 32-byte exchange token hash, got %d",
			len(activationParams.ExchangeTokenHash),
		)
	}

	if result.ExchangeToken == "" {
		t.Error(
			"expected raw exchange token in result",
		)
	}

	expectedExchangeHash := HashToken(
		result.ExchangeToken,
	)

	if !bytes.Equal(
		expectedExchangeHash,
		activationParams.ExchangeTokenHash,
	) {
		t.Error(
			"stored exchange token hash does not match returned exchange token",
		)
	}

	if string(activationParams.ExchangeTokenHash) ==
		result.ExchangeToken {
		t.Error(
			"raw exchange token must not be stored",
		)
	}

	if result.ActivationURL == "" {
		t.Error(
			"expected activation URL",
		)
	}

	if !activationParams.ExpiresAt.Equal(
		result.ExpiresAt,
	) {
		t.Error(
			"activation expiration and result expiration differ",
		)
	}

	if time.Until(result.ExpiresAt) <= 0 {
		t.Error(
			"expected activation expiration in future",
		)
	}

	const activationPrefix = "https://t.me/foreverlife_test_bot?start="

	if !strings.HasPrefix(
		result.ActivationURL,
		activationPrefix,
	) {
		t.Fatalf(
			"unexpected activation URL: %q",
			result.ActivationURL,
		)
	}

	telegramToken := strings.TrimPrefix(
		result.ActivationURL,
		activationPrefix,
	)

	if telegramToken == "" {
		t.Fatal(
			"activation URL contains empty telegram token",
		)
	}

	if !bytes.Equal(
		HashToken(telegramToken),
		activationParams.TelegramTokenHash,
	) {
		t.Error(
			"stored telegram token hash does not match activation URL token",
		)
	}
}

func TestService_Register_Validation(
	t *testing.T,
) {
	t.Parallel()

	tests := []struct {
		name  string
		input RegisterInput
		want  error
	}{
		{
			name: "first name required",
			input: RegisterInput{
				FirstName:            " ",
				LastName:             "Doe",
				Phone:                "+998901234567",
				SponsorID:            1,
				Password:             "password123",
				PasswordConfirmation: "password123",
			},
			want: ErrFirstNameRequired,
		},
		{
			name: "last name required",
			input: RegisterInput{
				FirstName:            "John",
				LastName:             " ",
				Phone:                "+998901234567",
				SponsorID:            1,
				Password:             "password123",
				PasswordConfirmation: "password123",
			},
			want: ErrLastNameRequired,
		},
		{
			name: "invalid sponsor id",
			input: RegisterInput{
				FirstName:            "John",
				LastName:             "Doe",
				Phone:                "+998901234567",
				SponsorID:            0,
				Password:             "password123",
				PasswordConfirmation: "password123",
			},
			want: ErrInvalidSponsor,
		},
		{
			name: "password mismatch",
			input: RegisterInput{
				FirstName:            "John",
				LastName:             "Doe",
				Phone:                "+998901234567",
				SponsorID:            1,
				Password:             "password123",
				PasswordConfirmation: "different123",
			},
			want: ErrPasswordMismatch,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				service := &Service{
					defaultPhoneRegion: "UZ",
				}

				_, err := service.Register(
					context.Background(),
					tt.input,
				)

				if !errors.Is(err, tt.want) {
					t.Fatalf(
						"expected %v, got %v",
						tt.want,
						err,
					)
				}
			},
		)
	}
}

func TestService_Register_SponsorNotFound(
	t *testing.T,
) {
	t.Parallel()

	users := &fakeUserRepository{
		findSponsorByIDFn: func(
			ctx context.Context,
			id int64,
		) (*model.User, error) {
			return nil, model.ErrUserNotFound
		},
	}

	service := newTestService(
		testServiceDeps{
			users: users,
		},
	)

	_, err := service.Register(
		context.Background(),
		validRegisterInput(),
	)

	if !errors.Is(err, ErrInvalidSponsor) {
		t.Fatalf(
			"expected ErrInvalidSponsor, got %v",
			err,
		)
	}
}
func TestService_Register_BlockedSponsor(
	t *testing.T,
) {
	t.Parallel()

	users := &fakeUserRepository{
		findSponsorByIDFn: func(
			ctx context.Context,
			id int64,
		) (*model.User, error) {
			return &model.User{
				ID:     id,
				Status: model.StatusBlocked,
			}, nil
		},
	}

	service := newTestService(
		testServiceDeps{
			users: users,
		},
	)

	_, err := service.Register(
		context.Background(),
		validRegisterInput(),
	)

	if !errors.Is(err, ErrInvalidSponsor) {
		t.Fatalf(
			"expected ErrInvalidSponsor, got %v",
			err,
		)
	}
}
func validRegisterInput() RegisterInput {
	return RegisterInput{
		FirstName:            "John",
		LastName:             "Doe",
		Phone:                "+998901234567",
		SponsorID:            100,
		Password:             "password123",
		PasswordConfirmation: "password123",
	}
}

func TestService_Register_PhoneAlreadyExists(
	t *testing.T,
) {
	t.Parallel()

	users := &fakeUserRepository{
		findSponsorByIDFn: func(
			ctx context.Context,
			id int64,
		) (*model.User, error) {
			return &model.User{
				ID:     id,
				Status: model.StatusActive,
			}, nil
		},

		createFn: func(
			ctx context.Context,
			params model.CreateParams,
		) (*model.User, error) {
			return nil, model.ErrPhoneAlreadyExists
		},
	}

	service := newTestService(
		testServiceDeps{
			users: users,
		},
	)

	_, err := service.Register(
		context.Background(),
		validRegisterInput(),
	)

	if !errors.Is(err, ErrPhoneExists) {
		t.Fatalf(
			"expected ErrPhoneExists, got %v",
			err,
		)
	}
}

func TestService_Register_PublicIDGenerationFails(
	t *testing.T,
) {
	t.Parallel()

	expectedErr := errors.New(
		"public id generation failed",
	)

	users := &fakeUserRepository{
		findSponsorByIDFn: func(
			ctx context.Context,
			id int64,
		) (*model.User, error) {
			return &model.User{
				ID:     id,
				Status: model.StatusActive,
			}, nil
		},

		createFn: func(
			ctx context.Context,
			params model.CreateParams,
		) (*model.User, error) {
			return &model.User{
				ID:     101,
				Status: model.StatusPending,
			}, nil
		},
	}

	publicIDs := &fakePublicIDGenerator{
		generateFn: func(
			id int64,
		) (string, error) {
			return "", expectedErr
		},
	}
	service := newTestService(
		testServiceDeps{
			users:     users,
			publicIDs: publicIDs,
		},
	)

	_, err := service.Register(
		context.Background(),
		validRegisterInput(),
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf(
			"expected public id error, got %v",
			err,
		)
	}
}

func TestService_Register_ActivationCreationFails(
	t *testing.T,
) {
	t.Parallel()

	expectedErr := errors.New(
		"activation creation failed",
	)

	users := &fakeUserRepository{
		findSponsorByIDFn: func(
			ctx context.Context,
			id int64,
		) (*model.User, error) {
			return &model.User{
				ID:     id,
				Status: model.StatusActive,
			}, nil
		},

		createFn: func(
			ctx context.Context,
			params model.CreateParams,
		) (*model.User, error) {
			return &model.User{
				ID:     101,
				Status: model.StatusPending,
			}, nil
		},

		setPublicIDFn: func(
			ctx context.Context,
			userID int64,
			publicID string,
		) error {
			return nil
		},
	}

	activations := &fakeActivationRepository{
		createFn: func(
			ctx context.Context,
			params model.CreateActivationParams,
		) (*model.TelegramActivation, error) {
			return nil, expectedErr
		},
	}

	publicIDs := &fakePublicIDGenerator{
		generateFn: func(
			id int64,
		) (string, error) {
			return "AB12CD34", nil
		},
	}
	service := newTestService(
		testServiceDeps{
			users:       users,
			activations: activations,
			publicIDs:   publicIDs,
		},
	)

	_, err := service.Register(
		context.Background(),
		validRegisterInput(),
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf(
			"expected activation error, got %v",
			err,
		)
	}
}
