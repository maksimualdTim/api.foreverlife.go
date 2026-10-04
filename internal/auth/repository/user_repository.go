package repository

import (
	"context"
	"errors"
	"fmt"

	"api.foreverlire.pro/internal/auth/model"
	"api.foreverlire.pro/internal/database"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Repository struct {
	db database.DBTX
}

func NewUserRepository(db database.DBTX) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(
	ctx context.Context,
	params model.CreateParams,
) (*model.User, error) {
	var result model.User

	err := r.db.QueryRow(
		ctx,
		`
		INSERT INTO users (
			first_name,
			last_name,
			phone,
			password_hash,
			sponsor_id,
			status
		)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING
			id,
			first_name,
			last_name,
			phone,
			password_hash,
			sponsor_id,
			status,
			created_at,
			updated_at
		`,
		params.FirstName,
		params.LastName,
		params.Phone,
		params.PasswordHash,
		params.SponsorID,
		params.Status,
	).Scan(
		&result.ID,
		&result.FirstName,
		&result.LastName,
		&result.Phone,
		&result.PasswordHash,
		&result.SponsorID,
		&result.Status,
		&result.CreatedAt,
		&result.UpdatedAt,
	)

	if err != nil {
		return nil, mapCreateError(err)
	}

	return &result, nil
}

func (r *Repository) FindSponsorByID(
	ctx context.Context,
	id int64,
) (*model.User, error) {
	var result model.User

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			id,
			public_id,
			first_name,
			last_name,
			phone,
			status,
			created_at,
			updated_at
		FROM users
		WHERE id = $1
		  AND deleted_at IS NULL
		`,
		id,
	).Scan(
		&result.ID,
		&result.PublicID,
		&result.FirstName,
		&result.LastName,
		&result.Phone,
		&result.Status,
		&result.CreatedAt,
		&result.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, model.ErrUserNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("find sponsor: %w", err)
	}

	return &result, nil
}

func mapCreateError(err error) error {

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) &&
		pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "users_phone_unique":
			return model.ErrPhoneAlreadyExists
		case "users_public_id_unique":
			return model.ErrPublicIDCollision
		}
	}
	return fmt.Errorf(
		"create user: %w",
		err,
	)

}

func (r *Repository) FindByPhone(
	ctx context.Context,
	phone string,
) (*model.User, error) {
	var result model.User

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			id,
			public_id,
			first_name,
			last_name,
			phone,
			password_hash,
			sponsor_id,
			telegram_user_id,
			telegram_username,
			status,
			phone_verified_at,
			activated_at,
			created_at,
			updated_at,
			deleted_at
		FROM users
		WHERE phone = $1
			AND deleted_at IS NULL
		LIMIT 1
		`,
		phone,
	).Scan(
		&result.ID,
		&result.PublicID,
		&result.FirstName,
		&result.LastName,
		&result.Phone,
		&result.PasswordHash,
		&result.SponsorID,
		&result.TelegramUserID,
		&result.TelegramUsername,
		&result.Status,
		&result.PhoneVerifiedAt,
		&result.ActivatedAt,
		&result.CreatedAt,
		&result.UpdatedAt,
		&result.DeletedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, model.ErrUserNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("find user by phone: %w", err)
	}

	return &result, nil
}

func (r *Repository) SetPublicID(
	ctx context.Context,
	userID int64,
	publicID string,
) error {
	result, err := r.db.Exec(
		ctx,
		`
		UPDATE users
		SET
			public_id = $1,
			updated_at = NOW()
		WHERE id = $2
		  AND public_id IS NULL
		`,
		publicID,
		userID,
	)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "users_public_id_unique" {
			return model.ErrPublicIDCollision
		}

		return fmt.Errorf(
			"set user public id: %w",
			err,
		)
	}

	if result.RowsAffected() != 1 {
		return fmt.Errorf(
			"set user public id: expected 1 affected row, got %d",
			result.RowsAffected(),
		)
	}

	return nil
}

func (r *Repository) ActivateTelegram(
	ctx context.Context,
	userID int64,
	telegramUserID int64,
	telegramUsername *string,
) error {
	result, err := r.db.Exec(
		ctx,
		`
		UPDATE users
		SET
			telegram_user_id = $1,
			telegram_username = $2,
			status = $3,
			phone_verified_at = NOW(),
			activated_at = NOW(),
			updated_at = NOW()
		WHERE id = $4
		  AND status = $5
		  AND deleted_at IS NULL
		`,
		telegramUserID,
		telegramUsername,
		model.StatusActive,
		userID,
		model.StatusPending,
	)

	if err != nil {
		return fmt.Errorf(
			"activate user via telegram: %w",
			err,
		)
	}

	if result.RowsAffected() != 1 {
		return model.ErrUserNotFound
	}

	return nil
}

func (r *Repository) FindByID(
	ctx context.Context,
	id int64,
) (*model.User, error) {
	var result model.User

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			id,
			public_id,
			first_name,
			last_name,
			balance,
			phone,
			password_hash,
			sponsor_id,
			telegram_user_id,
			telegram_username,
			status,
			role,
			phone_verified_at,
			activated_at,
			created_at,
			updated_at,
			deleted_at
		FROM users
		WHERE id = $1
		  AND deleted_at IS NULL
		`,
		id,
	).Scan(
		&result.ID,
		&result.PublicID,
		&result.FirstName,
		&result.LastName,
		&result.Balance,
		&result.Phone,
		&result.PasswordHash,
		&result.SponsorID,
		&result.TelegramUserID,
		&result.TelegramUsername,
		&result.Status,
		&result.Role,
		&result.PhoneVerifiedAt,
		&result.ActivatedAt,
		&result.CreatedAt,
		&result.UpdatedAt,
		&result.DeletedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, model.ErrUserNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"find user by id: %w",
			err,
		)
	}

	return &result, nil
}

func (r *Repository) SearchSponsors(
	ctx context.Context,
	search string,
	phoneSearch string,
	limit int,
) ([]model.SponsorSearchResult, error) {
	rows, err := r.db.Query(
		ctx,
		`
		SELECT
			id,
			public_id,
			phone,
			first_name,
			last_name
		FROM users
		WHERE status = 'active'
		  AND deleted_at IS NULL
		  AND (
				public_id ILIKE $1 || '%'
				OR first_name ILIKE '%' || $1 || '%'
				OR last_name ILIKE '%' || $1 || '%'
				OR (
					first_name || ' ' || last_name
				) ILIKE '%' || $1 || '%'
				OR (
					$2 <> ''
					AND regexp_replace(
						phone,
						'\D',
						'',
						'g'
					) ILIKE '%' || $2 || '%'
				)
		  )
		ORDER BY
			CASE
				WHEN public_id = $1 THEN 0

				WHEN public_id ILIKE $1 || '%' THEN 1

				WHEN first_name ILIKE $1 || '%' THEN 2

				WHEN last_name ILIKE $1 || '%' THEN 3

				WHEN (
					first_name || ' ' || last_name
				) ILIKE $1 || '%' THEN 4

				WHEN (
					$2 <> ''
					AND regexp_replace(
						phone,
						'\D',
						'',
						'g'
					) ILIKE $2 || '%'
				) THEN 5

				ELSE 6
			END,
			first_name,
			last_name
		LIMIT $3
		`,
		search,
		phoneSearch,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"search sponsors: %w",
			err,
		)
	}
	defer rows.Close()

	results := make(
		[]model.SponsorSearchResult,
		0,
	)

	for rows.Next() {
		var result model.SponsorSearchResult

		if err := rows.Scan(
			&result.ID,
			&result.PublicID,
			&result.Phone,
			&result.FirstName,
			&result.LastName,
		); err != nil {
			return nil, fmt.Errorf(
				"scan sponsor: %w",
				err,
			)
		}

		results = append(
			results,
			result,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate sponsors: %w",
			err,
		)
	}

	return results, nil
}

func (r *Repository) UpdatePasswordHash(
	ctx context.Context,
	userID int64,
	passwordHash string,
) error {
	result, err := r.db.Exec(
		ctx,
		`
		UPDATE users
		SET
			password_hash = $2,
			updated_at = NOW()
		WHERE id = $1
		`,
		userID,
		passwordHash,
	)
	if err != nil {
		return fmt.Errorf(
			"update password hash: %w",
			err,
		)
	}

	if result.RowsAffected() != 1 {
		return model.ErrUserNotFound
	}

	return nil
}
