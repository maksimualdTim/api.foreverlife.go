package service

import (
	"context"

	"api.foreverlire.pro/internal/auth/model"
)

type fakeUserRepository struct {
	findSponsorByIDFn func(
		ctx context.Context,
		id int64,
	) (*model.User, error)

	findByIDFn func(
		ctx context.Context,
		id int64,
	) (*model.User, error)

	findByPhoneFn func(
		ctx context.Context,
		phone string,
	) (*model.User, error)

	createFn func(
		ctx context.Context,
		params model.CreateParams,
	) (*model.User, error)

	setPublicIDFn func(
		ctx context.Context,
		userID int64,
		publicID string,
	) error

	activateTelegramFn func(
		ctx context.Context,
		userID int64,
		telegramUserID int64,
		telegramUsername *string,
	) error
}

func (f *fakeUserRepository) FindSponsorByID(
	ctx context.Context,
	id int64,
) (*model.User, error) {
	if f.findSponsorByIDFn == nil {
		panic("unexpected call to FindSponsorByID")
	}

	return f.findSponsorByIDFn(ctx, id)
}

func (f *fakeUserRepository) Create(
	ctx context.Context,
	params model.CreateParams,
) (*model.User, error) {
	if f.createFn == nil {
		panic("unexpected call to Create")
	}

	return f.createFn(ctx, params)
}

func (f *fakeUserRepository) SetPublicID(
	ctx context.Context,
	userID int64,
	publicID string,
) error {
	if f.setPublicIDFn == nil {
		panic("unexpected call to SetPublicID")
	}

	return f.setPublicIDFn(
		ctx,
		userID,
		publicID,
	)
}
func (f *fakeUserRepository) FindByID(
	ctx context.Context,
	id int64,
) (*model.User, error) {
	if f.findByIDFn == nil {
		panic("unexpected call to FindByID")
	}

	return f.findByIDFn(
		ctx,
		id,
	)
}
func (f *fakeUserRepository) FindByPhone(
	ctx context.Context,
	phone string,
) (*model.User, error) {
	if f.findByPhoneFn == nil {
		panic("unexpected call to FindByID")
	}

	return f.findByPhoneFn(
		ctx,
		phone,
	)
}

func (f *fakeUserRepository) ActivateTelegram(
	ctx context.Context,
	userID int64,
	telegramUserID int64,
	telegramUsername *string,
) error {
	if f.activateTelegramFn == nil {
		panic("unexpected call to ActivateTelegram")
	}

	return f.activateTelegramFn(
		ctx,
		userID,
		telegramUserID,
		telegramUsername,
	)
}

type fakeActivationRepository struct {
	createFn func(
		ctx context.Context,
		params model.CreateActivationParams,
	) (*model.TelegramActivation, error)

	findByTelegramTokenHashFn func(
		ctx context.Context,
		hash []byte,
	) (*model.TelegramActivation, error)

	findByExchangeTokenHashFn func(
		ctx context.Context,
		hash []byte,
	) (*model.TelegramActivation, error)

	bindTelegramUserFn func(
		ctx context.Context,
		activationID int64,
		telegramUserID int64,
	) error

	findPendingByTelegramUserIDFn func(
		ctx context.Context,
		telegramUserID int64,
	) (*model.TelegramActivation, error)

	markVerifiedFn func(
		ctx context.Context,
		activationID int64,
	) error

	markConsumedFn func(
		ctx context.Context,
		activationID int64,
	) error
}

func (f *fakeActivationRepository) Create(
	ctx context.Context,
	params model.CreateActivationParams,
) (*model.TelegramActivation, error) {
	if f.createFn == nil {
		panic("unexpected call to activation Create")
	}

	return f.createFn(ctx, params)
}
func (f *fakeActivationRepository) FindByTelegramTokenHash(
	ctx context.Context,
	hash []byte,
) (*model.TelegramActivation, error) {
	if f.findByTelegramTokenHashFn == nil {
		panic(
			"unexpected call to FindByTelegramTokenHash",
		)
	}

	return f.findByTelegramTokenHashFn(
		ctx,
		hash,
	)
}

func (f *fakeActivationRepository) FindByExchangeTokenHash(
	ctx context.Context,
	hash []byte,
) (*model.TelegramActivation, error) {
	if f.findByExchangeTokenHashFn == nil {
		panic(
			"unexpected call to FindByExchangeTokenHash",
		)
	}

	return f.findByExchangeTokenHashFn(
		ctx,
		hash,
	)
}

func (f *fakeActivationRepository) BindTelegramUser(
	ctx context.Context,
	activationID int64,
	telegramUserID int64,
) error {
	if f.bindTelegramUserFn == nil {
		panic(
			"unexpected call to BindTelegramUser",
		)
	}

	return f.bindTelegramUserFn(
		ctx,
		activationID,
		telegramUserID,
	)
}

func (f *fakeActivationRepository) FindPendingByTelegramUserID(
	ctx context.Context,
	telegramUserID int64,
) (*model.TelegramActivation, error) {
	if f.findPendingByTelegramUserIDFn == nil {
		panic(
			"unexpected call to FindPendingByTelegramUserID",
		)
	}

	return f.findPendingByTelegramUserIDFn(
		ctx,
		telegramUserID,
	)
}

func (f *fakeActivationRepository) MarkVerified(
	ctx context.Context,
	activationID int64,
) error {
	if f.markVerifiedFn == nil {
		panic(
			"unexpected call to MarkVerified",
		)
	}

	return f.markVerifiedFn(
		ctx,
		activationID,
	)
}

func (f *fakeActivationRepository) MarkConsumed(
	ctx context.Context,
	activationID int64,
) error {
	if f.markConsumedFn == nil {
		panic(
			"unexpected call to MarkConsumed",
		)
	}

	return f.markConsumedFn(
		ctx,
		activationID,
	)
}

type fakeTransactor struct {
	called bool
}

func (f *fakeTransactor) WithinTransaction(
	ctx context.Context,
	fn func(context.Context) error,
) error {
	f.called = true

	return fn(ctx)
}

type fakePublicIDGenerator struct {
	generateFn func(
		id int64,
	) (string, error)
}

func (f *fakePublicIDGenerator) Generate(
	id int64,
) (string, error) {
	return f.generateFn(id)
}

type testServiceDeps struct {
	users         UserRepository
	activations   ActivationRepository
	refreshTokens RefreshTokenRepository
	transactor    Transactor
	publicIDs     PublicIDGenerator
	accessTokens  AccessTokens
}

func newTestService(
	deps testServiceDeps,
) *Service {
	if deps.users == nil {
		deps.users = &fakeUserRepository{}
	}

	if deps.activations == nil {
		deps.activations =
			&fakeActivationRepository{}
	}

	if deps.refreshTokens == nil {
		deps.refreshTokens =
			&fakeRefreshTokenRepository{}
	}

	if deps.transactor == nil {
		deps.transactor =
			&fakeTransactor{}
	}

	if deps.publicIDs == nil {
		deps.publicIDs =
			&fakePublicIDGenerator{}
	}

	if deps.accessTokens == nil {
		deps.accessTokens =
			&fakeAccessTokens{}
	}

	return NewService(
		deps.users,
		deps.activations,
		deps.refreshTokens,
		deps.transactor,
		deps.publicIDs,
		deps.accessTokens,
		"UZ",
		"foreverlife_test_bot",
	)
}

type fakeRefreshTokenRepository struct {
	createFn func(
		ctx context.Context,
		params model.CreateRefreshTokenParams,
	) (*model.RefreshToken, error)

	findByTokenHashFn func(
		ctx context.Context,
		hash []byte,
	) (*model.RefreshToken, error)

	revokeFn func(
		ctx context.Context,
		tokenID int64,
	) error
}

func (f *fakeRefreshTokenRepository) Create(
	ctx context.Context,
	params model.CreateRefreshTokenParams,
) (*model.RefreshToken, error) {
	if f.createFn == nil {
		panic(
			"unexpected call to refresh token Create",
		)
	}

	return f.createFn(
		ctx,
		params,
	)
}

func (f *fakeRefreshTokenRepository) FindByTokenHash(
	ctx context.Context,
	hash []byte,
) (*model.RefreshToken, error) {
	if f.findByTokenHashFn == nil {
		panic(
			"unexpected call to refresh token FindByTokenHash",
		)
	}

	return f.findByTokenHashFn(
		ctx,
		hash,
	)
}

func (f *fakeRefreshTokenRepository) Revoke(
	ctx context.Context,
	tokenID int64,
) error {
	if f.revokeFn == nil {
		panic(
			"unexpected call to refresh token Revoke",
		)
	}

	return f.revokeFn(
		ctx,
		tokenID,
	)
}

type fakeAccessTokens struct {
	generateFn func(
		userID int64,
	) (string, error)
}

func (f *fakeAccessTokens) Generate(
	userID int64,
) (string, error) {
	if f.generateFn == nil {
		panic(
			"unexpected call to access token Generate",
		)
	}

	return f.generateFn(userID)
}
