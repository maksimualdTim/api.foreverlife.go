package handler

import (
	"context"
	"errors"
	"log"
	"net/http"

	"api.foreverlire.pro/internal/httpx"
	"api.foreverlire.pro/internal/tree/model"
	"api.foreverlire.pro/internal/tree/repository"
)

type StatusService interface {
	GetOverview(
		ctx context.Context,
		userID int64,
	) (*model.StatusOverview, error)
}

type StatusHandler struct {
	service StatusService
	logger  *log.Logger
}

func NewStatusHandler(
	service StatusService,
) *StatusHandler {
	return &StatusHandler{
		service: service,
	}
}

func (h *StatusHandler) GetOverview(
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
			"unauthorized",
		)
		return
	}

	overview, err := h.service.GetOverview(
		r.Context(),
		userID,
	)
	if err != nil {
		if errors.Is(
			err,
			repository.ErrTreeNodeNotFound,
		) {
			httpx.WriteError(
				w,
				http.StatusNotFound,
				"TREE_NODE_NOT_FOUND",
				"tree node not found",
			)
			return
		}

		h.logger.Printf(
			"get status overview: user_id=%d error=%v",
			userID,
			err,
		)

		httpx.WriteError(
			w,
			http.StatusInternalServerError,
			"ERROR",
			"internal server error",
		)
		return
	}

	httpx.WriteJSON(
		w,
		http.StatusOK,
		overview,
	)
}
