package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"api.foreverlire.pro/internal/auth/model"
	"api.foreverlire.pro/internal/auth/service"
	"api.foreverlire.pro/internal/httpx"
)

type AuthService interface {
	Register(
		ctx context.Context,
		input service.RegisterInput,
	) (*service.RegisterResult, error)

	ActivationStatus(
		ctx context.Context,
		exchangeToken string,
	) (model.ActivationStatus, error)

	ExchangeActivation(
		ctx context.Context,
		exchangeToken string,
	) (*service.ExchangeActivationResult, error)

	Login(
		ctx context.Context,
		input service.LoginInput,
	) (*service.TokenPair, error)

	Logout(
		ctx context.Context,
		rawToken string,
	) error

	Refresh(
		ctx context.Context,
		rawToken string,
	) (*service.TokenPair, error)
}

type authHandler struct {
	service AuthService
}

func NewAuthHandler(
	service AuthService,
) *authHandler {
	return &authHandler{
		service: service,
	}
}

type registerRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Phone     string `json:"phone"`

	SponsorID int64 `json:"sponsor_id"`

	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

type registerResponse struct {
	UserID int64 `json:"user_id"`

	PublicID string       `json:"public_id"`
	Status   model.Status `json:"status"`

	ActivationURL string `json:"activation_url"`
	ExchangeToken string `json:"exchange_token"`

	ExpiresAt time.Time `json:"expires_at"`
}

func (h *authHandler) Register(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request registerRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		httpx.WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_REQUEST",
			"Invalid request body.",
		)

		return
	}

	result, err := h.service.Register(
		r.Context(),
		service.RegisterInput{
			FirstName:            request.FirstName,
			LastName:             request.LastName,
			Phone:                request.Phone,
			SponsorID:            request.SponsorID,
			Password:             request.Password,
			PasswordConfirmation: request.PasswordConfirmation,
		},
	)
	if err != nil {
		h.handleRegisterError(w, err)
		return
	}

	httpx.WriteJSON(
		w,
		http.StatusCreated,
		registerResponse{
			UserID:        result.UserID,
			PublicID:      result.PublicID,
			Status:        result.Status,
			ActivationURL: result.ActivationURL,
			ExchangeToken: result.ExchangeToken,
			ExpiresAt:     result.ExpiresAt,
		},
	)
}

func (h *authHandler) handleRegisterError(
	w http.ResponseWriter,
	err error,
) {
	switch {
	case errors.Is(err, service.ErrFirstNameRequired):
		httpx.WriteError(
			w,
			http.StatusUnprocessableEntity,
			"FIRST_NAME_REQUIRED",
			"First name is required.",
		)

	case errors.Is(err, service.ErrLastNameRequired):
		httpx.WriteError(
			w,
			http.StatusUnprocessableEntity,
			"LAST_NAME_REQUIRED",
			"Last name is required.",
		)

	case errors.Is(err, service.ErrInvalidSponsor):
		httpx.WriteError(
			w,
			http.StatusUnprocessableEntity,
			"INVALID_SPONSOR",
			"Sponsor is invalid.",
		)

	case errors.Is(err, service.ErrPhoneExists):
		httpx.WriteError(
			w,
			http.StatusConflict,
			"PHONE_ALREADY_REGISTERED",
			"Phone number is already registered.",
		)

	case errors.Is(err, service.ErrPasswordMismatch):
		httpx.WriteError(
			w,
			http.StatusUnprocessableEntity,
			"PASSWORD_MISMATCH",
			"Password confirmation does not match.",
		)

	case errors.Is(err, service.ErrPasswordTooShort):
		httpx.WriteError(
			w,
			http.StatusUnprocessableEntity,
			"PASSWORD_SHORT",
			"Password is too short.",
		)

	default:
		log.Println(err)
		httpx.WriteError(
			w,
			http.StatusInternalServerError,
			"INTERNAL_ERROR",
			"Internal server error.",
		)
	}
}

type activationStatusResponse struct {
	Status model.ActivationStatus `json:"status"`
}

func (h *authHandler) ActivationStatus(
	w http.ResponseWriter,
	r *http.Request,
) {
	token, ok := httpx.BearerToken(
		r.Header.Get("Authorization"),
	)
	if !ok {
		httpx.WriteError(
			w,
			http.StatusUnauthorized,
			"INVALID_ACTIVATION_TOKEN",
			"Invalid activation token.",
		)
		return
	}

	status, err := h.service.ActivationStatus(
		r.Context(),
		token,
	)
	if err != nil {
		switch {
		case errors.Is(
			err,
			service.ErrInvalidExchangeToken,
		):
			httpx.WriteError(
				w,
				http.StatusUnauthorized,
				"INVALID_ACTIVATION_TOKEN",
				"Invalid activation token.",
			)

		default:
			httpx.WriteError(
				w,
				http.StatusInternalServerError,
				"INTERNAL_ERROR",
				"Internal server error.",
			)
		}

		return
	}

	httpx.WriteJSON(
		w,
		http.StatusOK,
		activationStatusResponse{
			Status: status,
		},
	)
}

type exchangeActivationResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
}

func (h *authHandler) ExchangeActivation(
	w http.ResponseWriter,
	r *http.Request,
) {
	token, ok := httpx.BearerToken(
		r.Header.Get("Authorization"),
	)
	if !ok {
		httpx.WriteError(
			w,
			http.StatusUnauthorized,
			"INVALID_ACTIVATION_TOKEN",
			"Invalid activation token.",
		)
		return
	}

	result, err := h.service.ExchangeActivation(
		r.Context(),
		token,
	)
	if err != nil {
		switch {
		case errors.Is(
			err,
			service.ErrInvalidExchangeToken,
		):
			httpx.WriteError(
				w,
				http.StatusUnauthorized,
				"INVALID_ACTIVATION_TOKEN",
				"Invalid activation token.",
			)

		case errors.Is(
			err,
			service.ErrActivationNotVerified,
		):
			httpx.WriteError(
				w,
				http.StatusConflict,
				"ACTIVATION_NOT_VERIFIED",
				"Activation is not verified.",
			)

		case errors.Is(
			err,
			service.ErrActivationExpired,
		):
			httpx.WriteError(
				w,
				http.StatusGone,
				"ACTIVATION_EXPIRED",
				"Activation has expired.",
			)

		default:
			httpx.WriteError(
				w,
				http.StatusInternalServerError,
				"INTERNAL_ERROR",
				"Internal server error.",
			)
		}

		return
	}

	httpx.WriteJSON(
		w,
		http.StatusOK,
		exchangeActivationResponse{
			AccessToken:  result.AccessToken,
			RefreshToken: result.RefreshToken,
			TokenType:    result.TokenType,
			ExpiresIn:    result.ExpiresIn,
		},
	)
}

type loginRequest struct {
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

func (h *authHandler) Login(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request loginRequest

	if err := json.NewDecoder(r.Body).Decode(
		&request,
	); err != nil {
		httpx.WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_REQUEST",
			"",
		)
		return
	}

	result, err := h.service.Login(
		r.Context(),
		service.LoginInput{
			Phone:    request.Phone,
			Password: request.Password,
		},
	)

	if errors.Is(
		err,
		service.ErrInvalidCredentials,
	) {
		httpx.WriteError(
			w,
			http.StatusUnauthorized,
			"INVALID_CREDENTIALS",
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
		newTokenResponse(result),
	)
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *authHandler) Refresh(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request refreshRequest

	if err := json.NewDecoder(r.Body).Decode(
		&request,
	); err != nil {
		httpx.WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_REQUEST",
			"",
		)
		return
	}

	result, err := h.service.Refresh(
		r.Context(),
		request.RefreshToken,
	)

	if errors.Is(
		err,
		service.ErrInvalidRefreshToken,
	) {
		httpx.WriteError(
			w,
			http.StatusUnauthorized,
			"INVALID_REFRESH_TOKEN",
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
		newTokenResponse(result),
	)
}

type logoutRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *authHandler) Logout(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request logoutRequest

	if err := json.NewDecoder(r.Body).Decode(
		&request,
	); err != nil {
		httpx.WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_REQUEST",
			"",
		)
		return
	}

	if err := h.service.Logout(
		r.Context(),
		request.RefreshToken,
	); err != nil {
		httpx.WriteError(
			w,
			http.StatusInternalServerError,
			"INTERNAL_ERROR",
			"",
		)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
}

func newTokenResponse(
	result *service.TokenPair,
) tokenResponse {
	return tokenResponse{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		TokenType:    result.TokenType,
		ExpiresIn:    result.ExpiresIn,
	}
}
