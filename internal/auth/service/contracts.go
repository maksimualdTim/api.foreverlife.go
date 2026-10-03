package service

import (
	"context"

	"api.foreverlire.pro/internal/auth/model"
)

type UserRepository interface {
	FindSponsorByID(
		ctx context.Context,
		id int64,
	) (*model.User, error)

	FindByID(
		ctx context.Context,
		id int64,
	) (*model.User, error)

	FindByPhone(
		ctx context.Context,
		phone string,
	) (*model.User, error)

	SearchSponsors(
		ctx context.Context,
		search string,
		phoneSearch string,
		limit int,
	) ([]model.SponsorSearchResult, error)

	Create(
		ctx context.Context,
		params model.CreateParams,
	) (*model.User, error)

	SetPublicID(
		ctx context.Context,
		userID int64,
		publicID string,
	) error

	ActivateTelegram(
		ctx context.Context,
		userID int64,
		telegramUserID int64,
		telegramUsername *string,
	) error

	UpdatePasswordHash(
		ctx context.Context,
		userID int64,
		passwordHash string,
	) error
}

type ActivationRepository interface {
	Create(
		ctx context.Context,
		params model.CreateActivationParams,
	) (*model.TelegramActivation, error)

	FindByTelegramTokenHash(
		ctx context.Context,
		hash []byte,
	) (*model.TelegramActivation, error)

	FindByExchangeTokenHash(
		ctx context.Context,
		hash []byte,
	) (*model.TelegramActivation, error)

	BindTelegramUser(
		ctx context.Context,
		activationID int64,
		telegramUserID int64,
	) error

	FindPendingByTelegramUserID(
		ctx context.Context,
		telegramUserID int64,
	) (*model.TelegramActivation, error)

	MarkVerified(
		ctx context.Context,
		activationID int64,
	) error

	MarkConsumed(
		ctx context.Context,
		activationID int64,
	) error
}

type Transactor interface {
	WithinTransaction(
		ctx context.Context,
		fn func(ctx context.Context) error,
	) error
}

type PublicIDGenerator interface {
	Generate(
		id int64,
	) (string, error)
}

type RefreshTokenRepository interface {
	Create(
		ctx context.Context,
		params model.CreateRefreshTokenParams,
	) (*model.RefreshToken, error)

	FindByTokenHash(
		ctx context.Context,
		hash []byte,
	) (*model.RefreshToken, error)

	Revoke(
		ctx context.Context,
		tokenID int64,
	) error

	Delete(
		ctx context.Context,
		tokenID int64,
	) error
}

type AccessTokens interface {
	Generate(
		userID int64,
	) (string, error)
}
