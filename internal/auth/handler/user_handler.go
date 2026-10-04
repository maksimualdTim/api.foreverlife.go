package handler

import (
	"context"
	"errors"
	"net/http"

	"api.foreverlire.pro/internal/auth/model"
	"api.foreverlire.pro/internal/auth/service"
	"api.foreverlire.pro/internal/httpx"
	"github.com/shopspring/decimal"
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
	PublicID  string          `json:"public_id"`
	Balance   decimal.Decimal `json:"balance"`
	Role      model.Role      `json:"role"`
	FirstName string          `json:"first_name"`
	LastName  string          `json:"last_name"`
	Phone     string          `json:"phone"`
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
			PublicID:  targetUser.PublicID,
			Balance:   targetUser.Balance,
			FirstName: targetUser.FirstName,
			LastName:  targetUser.LastName,
			Role:      targetUser.Role,
			Phone:     targetUser.Phone,
		},
	)
}
