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

const activationLifetime = 30 * time.Minute

var (
	ErrInvalidSponsor    = errors.New("invalid sponsor")
	ErrPhoneExists       = errors.New("phone already registered")
	ErrPasswordMismatch  = errors.New("password confirmation does not match")
	ErrFirstNameRequired = errors.New("first name is required")
	ErrLastNameRequired  = errors.New("last name is required")
)

type RegisterInput struct {
	FirstName            string
	LastName             string
	Phone                string
	SponsorID            int64
	Password             string
	PasswordConfirmation string
}

type RegisterResult struct {
	UserID        int64
	PublicID      string
	Status        model.Status
	ActivationURL string
	ExchangeToken string
	ExpiresAt     time.Time
}

func (s *Service) Register(
	ctx context.Context,
	input RegisterInput,
) (*RegisterResult, error) {
	firstName := strings.TrimSpace(input.FirstName)
	lastName := strings.TrimSpace(input.LastName)

	if firstName == "" {
		return nil, ErrFirstNameRequired
	}

	if lastName == "" {
		return nil, ErrLastNameRequired
	}

	if input.SponsorID <= 0 {
		return nil, ErrInvalidSponsor
	}

	if input.Password != input.PasswordConfirmation {
		return nil, ErrPasswordMismatch
	}

	if err := ValidatePassword(input.Password); err != nil {
		return nil, err
	}

	normalizedPhone, err := phone.Normalize(
		input.Phone,
		s.defaultPhoneRegion,
	)
	if err != nil {
		return nil, err
	}

	passwordHash, err := HashPassword(input.Password)
	if err != nil {
		return nil, fmt.Errorf(
			"hash password: %w",
			err,
		)
	}

	telegramToken, err := GenerateToken()
	if err != nil {
		return nil, fmt.Errorf(
			"generate telegram token: %w",
			err,
		)
	}

	exchangeToken, err := GenerateToken()
	if err != nil {
		return nil, fmt.Errorf(
			"generate exchange token: %w",
			err,
		)
	}

	expiresAt := time.Now().
		UTC().
		Add(activationLifetime)

	var createdUser *model.User

	err = s.transactor.WithinTransaction(
		ctx,
		func(ctx context.Context) error {
			sponsor, err := s.users.FindSponsorByID(
				ctx,
				input.SponsorID,
			)
			if errors.Is(err, model.ErrUserNotFound) {
				return ErrInvalidSponsor
			}

			if err != nil {
				return fmt.Errorf(
					"find sponsor: %w",
					err,
				)
			}

			if sponsor.Status != model.StatusActive {
				return ErrInvalidSponsor
			}

			createdUser, err = s.createUser(
				ctx,
				model.CreateParams{
					FirstName:    firstName,
					LastName:     lastName,
					Phone:        normalizedPhone,
					PasswordHash: passwordHash,
					Status:       model.StatusPending,
					SponsorID:    &sponsor.ID,
				},
			)
			if err != nil {
				return err
			}

			_, err = s.activations.Create(
				ctx,
				model.CreateActivationParams{
					UserID: createdUser.ID,
					TelegramTokenHash: HashToken(
						telegramToken,
					),
					ExchangeTokenHash: HashToken(
						exchangeToken,
					),
					ExpiresAt: expiresAt,
				},
			)
			if err != nil {
				return fmt.Errorf(
					"create activation: %w",
					err,
				)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return &RegisterResult{
		UserID:   createdUser.ID,
		PublicID: createdUser.PublicID,
		Status:   createdUser.Status,
		ActivationURL: fmt.Sprintf(
			"https://t.me/%s?start=%s",
			s.telegramBotUsername,
			telegramToken,
		),
		ExchangeToken: exchangeToken,
		ExpiresAt:     expiresAt,
	}, nil
}

func (s *Service) createUser(
	ctx context.Context,
	params model.CreateParams,
) (*model.User, error) {
	createdUser, err := s.users.Create(
		ctx,
		params,
	)

	if errors.Is(err, model.ErrPhoneAlreadyExists) {
		return nil, ErrPhoneExists
	}

	// This check is missing in your current code.
	if err != nil {
		return nil, fmt.Errorf(
			"create user: %w",
			err,
		)
	}

	publicID, err := s.publicIDs.Generate(
		createdUser.ID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"generate public id: %w",
			err,
		)
	}

	if err := s.users.SetPublicID(
		ctx,
		createdUser.ID,
		publicID,
	); err != nil {
		return nil, fmt.Errorf(
			"set public id: %w",
			err,
		)
	}

	createdUser.PublicID = publicID

	return createdUser, nil
}
