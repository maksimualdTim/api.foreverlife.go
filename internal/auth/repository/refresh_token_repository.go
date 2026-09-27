package repository

import (
	"context"
	"errors"
	"fmt"

	"api.foreverlire.pro/internal/auth/model"
	"api.foreverlire.pro/internal/database"
	"github.com/jackc/pgx/v5"
)

type refreshTokenRepository struct {
	db database.DBTX
}

func NewRefreshTokenRepository(
	db database.DBTX,
) *refreshTokenRepository {
	return &refreshTokenRepository{
		db: db,
	}
}

func (r *refreshTokenRepository) Create(
	ctx context.Context,
	params model.CreateRefreshTokenParams,
) (*model.RefreshToken, error) {
	var result model.RefreshToken

	err := r.db.QueryRow(
		ctx,
		`
		INSERT INTO refresh_tokens (
			user_id,
			token_hash,
			expires_at
		)
		VALUES ($1, $2, $3)
		RETURNING
			id,
			user_id,
			token_hash,
			expires_at,
			revoked_at,
			created_at
		`,
		params.UserID,
		params.TokenHash,
		params.ExpiresAt,
	).Scan(
		&result.ID,
		&result.UserID,
		&result.TokenHash,
		&result.ExpiresAt,
		&result.RevokedAt,
		&result.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"create refresh token: %w",
			err,
		)
	}

	return &result, nil
}

func (r *refreshTokenRepository) FindByTokenHash(
	ctx context.Context,
	hash []byte,
) (*model.RefreshToken, error) {
	var result model.RefreshToken

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			id,
			user_id,
			token_hash,
			expires_at,
			revoked_at,
			created_at
		FROM refresh_tokens
		WHERE token_hash = $1
		`,
		hash,
	).Scan(
		&result.ID,
		&result.UserID,
		&result.TokenHash,
		&result.ExpiresAt,
		&result.RevokedAt,
		&result.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, model.ErrRefreshTokenNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"find refresh token: %w",
			err,
		)
	}

	return &result, nil
}

func (r *refreshTokenRepository) Revoke(
	ctx context.Context,
	tokenID int64,
) error {
	result, err := r.db.Exec(
		ctx,
		`
		UPDATE refresh_tokens
		SET revoked_at = NOW()
		WHERE id = $1
		  AND revoked_at IS NULL
		`,
		tokenID,
	)
	if err != nil {
		return fmt.Errorf(
			"revoke refresh token: %w",
			err,
		)
	}

	if result.RowsAffected() != 1 {
		return model.ErrRefreshTokenNotFound
	}

	return nil
}

func (r *refreshTokenRepository) Delete(
	ctx context.Context,
	tokenID int64,
) error {
	result, err := r.db.Exec(
		ctx,
		`
		DELETE FROM refresh_tokens
		WHERE id = $1
		`,
		tokenID,
	)
	if err != nil {
		return fmt.Errorf(
			"delete refresh token: %w",
			err,
		)
	}

	if result.RowsAffected() != 1 {
		return model.ErrRefreshTokenNotFound
	}

	return nil
}
