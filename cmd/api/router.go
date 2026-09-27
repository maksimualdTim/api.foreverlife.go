package main

import (
	"net/http"

	"api.foreverlire.pro/internal/auth"
)

type AuthHandler interface {
	Register(
		w http.ResponseWriter,
		r *http.Request,
	)
	ActivationStatus(
		w http.ResponseWriter,
		r *http.Request,
	)
	ExchangeActivation(
		w http.ResponseWriter,
		r *http.Request,
	)
	Login(
		w http.ResponseWriter,
		r *http.Request,
	)
	SearchSponsors(
		w http.ResponseWriter,
		r *http.Request,
	)
	Refresh(
		w http.ResponseWriter,
		r *http.Request,
	)
	Logout(
		w http.ResponseWriter,
		r *http.Request,
	)
}
type UserHandler interface {
	Me(
		w http.ResponseWriter,
		r *http.Request,
	)
}

type Dependencies struct {
	Auth         AuthHandler
	Users        UserHandler
	AccessTokens auth.AccessTokenParser
}

func NewApiV1Router(
	deps Dependencies,
) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/auth/sponsors", deps.Auth.SearchSponsors)
	mux.HandleFunc("POST /api/v1/auth/register", deps.Auth.Register)
	mux.HandleFunc("GET /api/v1/auth/activation/status", deps.Auth.ActivationStatus)
	mux.HandleFunc("POST /api/v1/auth/activation/exchange", deps.Auth.ExchangeActivation)

	mux.HandleFunc("POST /api/v1/auth/login", deps.Auth.Login)
	mux.HandleFunc("POST /api/v1/auth/refresh", deps.Auth.Refresh)
	mux.Handle("POST /api/v1/auth/logout", auth.RequireAuth(deps.AccessTokens, http.HandlerFunc(deps.Auth.Logout)))

	mux.Handle("GET /api/v1/users/me", auth.RequireAuth(deps.AccessTokens, http.HandlerFunc(deps.Users.Me)))

	return mux
}
