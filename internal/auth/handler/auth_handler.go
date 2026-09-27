package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"api.foreverlire.pro/internal/auth/model"
	"api.foreverlire.pro/internal/auth/service"
	"api.foreverlire.pro/internal/config"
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
	) (*service.TokenPair, error)

	SearchSponsors(
		ctx context.Context,
		search string,
	) ([]model.SponsorSearchResult, error)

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
	cookies config.Config
}

func NewAuthHandler(
	service AuthService,
	cookies config.Config,
) *authHandler {
	return &authHandler{
		service: service,
		cookies: cookies,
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

	setAuthCookies(
		w,
		&service.TokenPair{
			AccessToken:           result.AccessToken,
			RefreshToken:          result.RefreshToken,
			TokenType:             result.TokenType,
			AccessTokenExpiresIn:  result.AccessTokenExpiresIn,
			RefreshTokenExpiresIn: result.RefreshTokenExpiresIn,
		},
		h.cookies,
	)

	w.WriteHeader(http.StatusNoContent)
}

type loginRequest struct {
	Phone    string `json:"phone"`
	Password string `json:"password"`
	Rembmer  bool   `json:"remember"`
}

func (h *authHandler) Login(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request loginRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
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
			Remember: request.Rembmer,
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
		log.Println(err)

		httpx.WriteError(
			w,
			http.StatusInternalServerError,
			"INTERNAL_ERROR",
			"",
		)
		return
	}

	setAuthCookies(
		w,
		result,
		h.cookies,
	)

	w.WriteHeader(http.StatusNoContent)
}

func (h *authHandler) Refresh(
	w http.ResponseWriter,
	r *http.Request,
) {
	cookie, err := r.Cookie(RefreshTokenCookieName)
	if err != nil {
		httpx.WriteError(
			w,
			http.StatusUnauthorized,
			"INVALID_REFRESH_TOKEN",
			"",
		)
		return
	}

	result, err := h.service.Refresh(
		r.Context(),
		cookie.Value,
	)

	if errors.Is(
		err,
		service.ErrInvalidRefreshToken,
	) {
		clearAuthCookies(
			w,
			h.cookies,
		)

		httpx.WriteError(
			w,
			http.StatusUnauthorized,
			"INVALID_REFRESH_TOKEN",
			"",
		)
		return
	}

	if err != nil {
		log.Println(err)

		httpx.WriteError(
			w,
			http.StatusInternalServerError,
			"INTERNAL_ERROR",
			"",
		)
		return
	}

	setAuthCookies(
		w,
		result,
		h.cookies,
	)

	w.WriteHeader(http.StatusNoContent)
}

func (h *authHandler) Logout(
	w http.ResponseWriter,
	r *http.Request,
) {
	cookie, err := r.Cookie(RefreshTokenCookieName)

	if err == nil && cookie.Value != "" {
		if err := h.service.Logout(
			r.Context(),
			cookie.Value,
		); err != nil {
			log.Println(err)

			httpx.WriteError(
				w,
				http.StatusInternalServerError,
				"INTERNAL_ERROR",
				"",
			)
			return
		}
	}

	clearAuthCookies(
		w,
		h.cookies,
	)

	w.WriteHeader(http.StatusNoContent)
}

type sponsorResponse struct {
	ID        int64  `json:"id"`
	PublicID  string `json:"public_id"`
	Phone     string `json:"phone"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

func (h *authHandler) SearchSponsors(
	w http.ResponseWriter,
	r *http.Request,
) {
	search := strings.TrimSpace(
		r.URL.Query().Get("search"),
	)

	results, err := h.service.SearchSponsors(
		r.Context(),
		search,
	)
	if err != nil {
		httpx.WriteError(
			w,
			http.StatusInternalServerError,
			"INTERNAL_ERROR",
			"",
		)
		return
	}

	data := make(
		[]sponsorResponse,
		0,
		len(results),
	)

	for _, result := range results {
		data = append(
			data,
			sponsorResponse{
				ID:        result.ID,
				PublicID:  result.PublicID,
				Phone:     result.Phone,
				FirstName: result.FirstName,
				LastName:  result.LastName,
			},
		)
	}

	httpx.WriteJSON(
		w,
		http.StatusOK,
		data,
	)
}
