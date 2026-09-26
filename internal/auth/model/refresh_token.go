package model

import (
	"errors"
	"time"
)

const RefreshTokenLifetime = 30 * 24 * time.Hour

var ErrRefreshTokenNotFound = errors.New("refresh token not found")

type RefreshToken struct {
	ID        int64
	UserID    int64
	TokenHash []byte
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}

type CreateRefreshTokenParams struct {
	UserID    int64
	TokenHash []byte
	ExpiresAt time.Time
}
