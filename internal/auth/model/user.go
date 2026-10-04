package model

import (
	"errors"
	"time"

	"github.com/shopspring/decimal"
)

type Status string

const (
	StatusPending Status = "pending"
	StatusActive  Status = "active"
	StatusBlocked Status = "blocked"
)

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrPhoneAlreadyExists = errors.New("phone already exists")
	ErrPublicIDCollision  = errors.New("public id collision")
)

type Role string

const (
	AdminRole       = "admin"
	PartnerRole     = "partner"
	ManagerRole     = "manager"
	AccountantRole  = "accountant"
	StorekeeperRole = "storekeeper"
)

type User struct {
	ID       int64
	PublicID string

	FirstName string
	LastName  string

	Balance decimal.Decimal

	Phone        string
	PasswordHash string

	SponsorID *int64

	TelegramUserID   *int64
	TelegramUsername *string

	Status Status

	Role Role

	PhoneVerifiedAt *time.Time
	ActivatedAt     *time.Time

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

type CreateParams struct {
	FirstName    string
	LastName     string
	Phone        string
	PasswordHash string
	SponsorID    *int64
	Status       Status
}

type SponsorSearchResult struct {
	ID        int64
	PublicID  string
	Phone     string
	FirstName string
	LastName  string
}
