package handler

import (
	"context"
	"errors"
	"net/http"
	"time"

	"api.foreverlire.pro/internal/auth/model"
	"api.foreverlire.pro/internal/auth/service"
	"api.foreverlire.pro/internal/httpx"
)

type UserService interface {
	Me(
		ctx context.Context,
		userID int64,
	) (*model.User, error)
}
type userHandler struct {
	service UserService
}

func NewUserHandler(
	service UserService,
) *userHandler {
	return &userHandler{
		service: service,
	}
}

type meResponse struct {
	ID       int64  `json:"id"`
	PublicID string `json:"public_id"`

	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Phone     string `json:"phone"`

	TelegramUsername *string `json:"telegram_username"`

	Status model.Status `json:"status"`

	PhoneVerifiedAt *time.Time `json:"phone_verified_at"`
	ActivatedAt     *time.Time `json:"activated_at"`
	CreatedAt       time.Time  `json:"created_at"`
}

func (h *userHandler) Me(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID, ok := httpx.UserID(
		r.Context(),
	)
	if !ok {
		httpx.WriteError(
			w,
			http.StatusUnauthorized,
			"UNAUTHORIZED",
			"",
		)

		return
	}

	targetUser, err := h.service.Me(
		r.Context(),
		userID,
	)
	if errors.Is(err, service.ErrUnauthorized) {
		httpx.WriteError(
			w,
			http.StatusUnauthorized,
			"UNAUTHORIZED",
			"",
		)

		return
	}

	if err != nil {
		httpx.WriteError(
			w,
			http.StatusInternalServerError,
			"INTERNAL_ERROR",
			"",
		)

		return
	}

	httpx.WriteJSON(
		w,
		http.StatusOK,
		meResponse{
			ID:       targetUser.ID,
			PublicID: targetUser.PublicID,

			FirstName: targetUser.FirstName,
			LastName:  targetUser.LastName,
			Phone:     targetUser.Phone,

			TelegramUsername: targetUser.TelegramUsername,

			Status: targetUser.Status,

			PhoneVerifiedAt: targetUser.PhoneVerifiedAt,
			ActivatedAt:     targetUser.ActivatedAt,
			CreatedAt:       targetUser.CreatedAt,
		},
	)
}
