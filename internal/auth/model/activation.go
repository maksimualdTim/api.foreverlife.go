package model

import (
	"errors"
	"time"
)

var ErrActivationNotFound = errors.New("activation not found")

type CreateActivationParams struct {
	UserID int64

	TelegramTokenHash []byte
	ExchangeTokenHash []byte

	ExpiresAt time.Time
}

type ActivationStatus string

const (
	ActivationStatusPending  ActivationStatus = "pending"
	ActivationStatusVerified ActivationStatus = "verified"
	ActivationStatusExpired  ActivationStatus = "expired"
)

type TelegramActivation struct {
	ID int64

	UserID         int64
	TelegramUserID *int64

	TelegramTokenHash []byte
	ExchangeTokenHash []byte

	ExpiresAt time.Time

	VerifiedAt *time.Time
	ConsumedAt *time.Time

	CreatedAt time.Time
}
