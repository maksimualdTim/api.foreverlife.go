package repository

import (
	"context"
	"errors"
	"fmt"

	"api.foreverlire.pro/internal/auth/model"
	"api.foreverlire.pro/internal/database"
	"github.com/jackc/pgx/v5"
)

type activationRepository struct {
	db database.DBTX
}

func NewActivationRepository(
	db database.DBTX,
) *activationRepository {
	return &activationRepository{
		db: db,
	}
}

func (r *activationRepository) Create(
	ctx context.Context,
	params model.CreateActivationParams,
) (*model.TelegramActivation, error) {
	var result model.TelegramActivation

	err := r.db.QueryRow(
		ctx,
		`
		INSERT INTO telegram_activations (
			user_id,
			telegram_token_hash,
			exchange_token_hash,
			expires_at
		)
		VALUES ($1, $2, $3, $4)
		RETURNING
			id,
			user_id,
			telegram_token_hash,
			exchange_token_hash,
			expires_at,
			verified_at,
			consumed_at,
			created_at
		`,
		params.UserID,
		params.TelegramTokenHash,
		params.ExchangeTokenHash,
		params.ExpiresAt,
	).Scan(
		&result.ID,
		&result.UserID,
		&result.TelegramTokenHash,
		&result.ExchangeTokenHash,
		&result.ExpiresAt,
		&result.VerifiedAt,
		&result.ConsumedAt,
		&result.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"create telegram activation: %w",
			err,
		)
	}

	return &result, nil
}

func (r *activationRepository) FindByTelegramTokenHash(
	ctx context.Context,
	hash []byte,
) (*model.TelegramActivation, error) {
	var result model.TelegramActivation

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			id,
			user_id,
			telegram_user_id,
			telegram_token_hash,
			exchange_token_hash,
			expires_at,
			verified_at,
			consumed_at,
			created_at
		FROM telegram_activations
		WHERE telegram_token_hash = $1
		`,
		hash,
	).Scan(
		&result.ID,
		&result.UserID,
		&result.TelegramUserID,
		&result.TelegramTokenHash,
		&result.ExchangeTokenHash,
		&result.ExpiresAt,
		&result.VerifiedAt,
		&result.ConsumedAt,
		&result.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, model.ErrActivationNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"find activation by telegram token: %w",
			err,
		)
	}

	return &result, nil
}

func (r *activationRepository) BindTelegramUser(
	ctx context.Context,
	activationID int64,
	telegramUserID int64,
) error {
	result, err := r.db.Exec(
		ctx,
		`
		UPDATE telegram_activations
		SET telegram_user_id = $1
		WHERE id = $2
		  AND verified_at IS NULL
		  AND consumed_at IS NULL
		  AND expires_at > NOW()
		`,
		telegramUserID,
		activationID,
	)

	if err != nil {
		return fmt.Errorf(
			"bind telegram user: %w",
			err,
		)
	}

	if result.RowsAffected() != 1 {
		return model.ErrActivationNotFound
	}

	return nil
}

func (r *activationRepository) FindPendingByTelegramUserID(
	ctx context.Context,
	telegramUserID int64,
) (*model.TelegramActivation, error) {
	var result model.TelegramActivation

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			id,
			user_id,
			telegram_user_id,
			telegram_token_hash,
			exchange_token_hash,
			expires_at,
			verified_at,
			consumed_at,
			created_at
		FROM telegram_activations
		WHERE telegram_user_id = $1
		  AND verified_at IS NULL
		  AND consumed_at IS NULL
		  AND expires_at > NOW()
		ORDER BY created_at DESC
		LIMIT 1
		`,
		telegramUserID,
	).Scan(
		&result.ID,
		&result.UserID,
		&result.TelegramUserID,
		&result.TelegramTokenHash,
		&result.ExchangeTokenHash,
		&result.ExpiresAt,
		&result.VerifiedAt,
		&result.ConsumedAt,
		&result.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, model.ErrActivationNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"find pending telegram activation: %w",
			err,
		)
	}

	return &result, nil
}

func (r *activationRepository) MarkVerified(
	ctx context.Context,
	activationID int64,
) error {
	result, err := r.db.Exec(
		ctx,
		`
		UPDATE telegram_activations
		SET verified_at = NOW()
		WHERE id = $1
		  AND verified_at IS NULL
		  AND consumed_at IS NULL
		  AND expires_at > NOW()
		`,
		activationID,
	)
	if err != nil {
		return fmt.Errorf(
			"mark telegram activation verified: %w",
			err,
		)
	}

	if result.RowsAffected() != 1 {
		return model.ErrActivationNotFound
	}

	return nil
}
func (r *activationRepository) MarkConsumed(
	ctx context.Context,
	activationID int64,
) error {
	result, err := r.db.Exec(
		ctx,
		`
		UPDATE telegram_activations
		SET consumed_at = NOW()
		WHERE id = $1
		  AND verified_at IS NOT NULL
		  AND consumed_at IS NULL
		  AND expires_at > NOW()
		`,
		activationID,
	)
	if err != nil {
		return fmt.Errorf(
			"mark activation consumed: %w",
			err,
		)
	}

	if result.RowsAffected() != 1 {
		return model.ErrActivationNotFound
	}

	return nil
}

func (r *activationRepository) FindByExchangeTokenHash(
	ctx context.Context,
	hash []byte,
) (*model.TelegramActivation, error) {
	var result model.TelegramActivation

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			id,
			user_id,
			telegram_user_id,
			telegram_token_hash,
			exchange_token_hash,
			expires_at,
			verified_at,
			consumed_at,
			created_at
		FROM telegram_activations
		WHERE exchange_token_hash = $1
		`,
		hash,
	).Scan(
		&result.ID,
		&result.UserID,
		&result.TelegramUserID,
		&result.TelegramTokenHash,
		&result.ExchangeTokenHash,
		&result.ExpiresAt,
		&result.VerifiedAt,
		&result.ConsumedAt,
		&result.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, model.ErrActivationNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"find activation by exchange token: %w",
			err,
		)
	}

	return &result, nil
}
