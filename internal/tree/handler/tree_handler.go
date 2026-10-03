package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"api.foreverlire.pro/internal/httpx"
	"api.foreverlire.pro/internal/tree/model"
	"api.foreverlire.pro/internal/tree/repository"
)

type TreeService interface {
	GetTree(
		ctx context.Context,
		currentUserID int64,
		publicID *string,
		depth int,
	) (*model.PartnerTreeNode, error)

	Search(
		ctx context.Context,
		currentUserID int64,
		query string,
		limit int,
	) ([]model.TreeSearchResult, error)
}

type treeHandler struct {
	service TreeService
}

func NewTreeHandler(
	service TreeService,
) *treeHandler {
	return &treeHandler{
		service: service,
	}
}

func (h *treeHandler) GetTree(
	w http.ResponseWriter,
	r *http.Request,
) {
	currentUserID, ok := httpx.UserID(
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

	var publicID *string

	value := strings.TrimSpace(
		r.PathValue("publicId"),
	)

	if value != "" && value != "me" {
		publicID = &value
	}

	depth := model.DefaultTreeDepth

	if rawDepth := strings.TrimSpace(
		r.URL.Query().Get("depth"),
	); rawDepth != "" {
		parsedDepth, err := strconv.Atoi(rawDepth)
		if err != nil || parsedDepth < 0 {
			httpx.WriteError(
				w,
				http.StatusBadRequest,
				"INVALID_DEPTH",
				"invalid depth",
			)
			return
		}

		depth = parsedDepth
	}

	tree, err := h.service.GetTree(
		r.Context(),
		currentUserID,
		publicID,
		depth,
	)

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

	if err != nil {
		// log
		httpx.WriteError(
			w,
			http.StatusInternalServerError,
			"ERROR",
			"internal service error",
		)
		return
	}

	httpx.WriteJSON(
		w,
		http.StatusOK,
		tree,
	)
}

func (h *treeHandler) Search(
	w http.ResponseWriter,
	r *http.Request,
) {
	currentUserID, ok := httpx.UserID(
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

	query := strings.TrimSpace(
		r.URL.Query().Get("q"),
	)

	limit := model.DefaultSearchLimit

	if rawLimit := strings.TrimSpace(
		r.URL.Query().Get("limit"),
	); rawLimit != "" {
		value, err := strconv.Atoi(rawLimit)
		if err != nil || value <= 0 {
			httpx.WriteError(
				w,
				http.StatusBadRequest,
				"INVALID_LIMIT",
				"invalid limit",
			)
			return
		}

		limit = value
	}

	results, err := h.service.Search(
		r.Context(),
		currentUserID,
		query,
		limit,
	)
	if err != nil {
		httpx.WriteError(
			w,
			http.StatusInternalServerError,
			"ERROR",
			"internal service error",
		)
		return
	}

	httpx.WriteJSON(
		w,
		http.StatusOK,
		results,
	)
}
