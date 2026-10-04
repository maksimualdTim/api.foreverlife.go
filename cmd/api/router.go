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

type TreeHandler interface {
	GetTree(
		w http.ResponseWriter,
		r *http.Request,
	)

	Search(
		w http.ResponseWriter,
		r *http.Request,
	)

	GetPersonalPartners(
		w http.ResponseWriter,
		r *http.Request,
	)
}
type StatusHandler interface {
	GetOverview(
		w http.ResponseWriter,
		r *http.Request,
	)
}

type Dependencies struct {
	Auth         AuthHandler
	Users        UserHandler
	Tree         TreeHandler
	Status       StatusHandler
	AccessTokens auth.AccessTokenParser
}

func NewApiV1Router(
	deps Dependencies,
) http.Handler {
	mux := http.NewServeMux()

	// auth
	mux.HandleFunc("GET /api/v1/auth/sponsors", deps.Auth.SearchSponsors)
	mux.HandleFunc("POST /api/v1/auth/register", deps.Auth.Register)
	mux.HandleFunc("GET /api/v1/auth/activation/status", deps.Auth.ActivationStatus)
	mux.HandleFunc("POST /api/v1/auth/activation/exchange", deps.Auth.ExchangeActivation)

	mux.HandleFunc("POST /api/v1/auth/login", deps.Auth.Login)
	mux.HandleFunc("POST /api/v1/auth/refresh", deps.Auth.Refresh)
	mux.HandleFunc("POST /api/v1/auth/logout", deps.Auth.Logout)

	mux.Handle("GET /api/v1/users/me", auth.RequireAuth(deps.AccessTokens, http.HandlerFunc(deps.Users.Me)))

	// tree
	mux.Handle("GET /api/v1/tree/search", auth.RequireAuth(deps.AccessTokens, http.HandlerFunc(deps.Tree.Search)))
	mux.Handle("GET /api/v1/tree/{publicId}", auth.RequireAuth(deps.AccessTokens, http.HandlerFunc(deps.Tree.GetTree)))
	mux.Handle("GET /api/v1/tree/personal-partners", auth.RequireAuth(deps.AccessTokens, http.HandlerFunc(deps.Tree.GetPersonalPartners)))
	mux.Handle("GET /api/v1/tree/status", auth.RequireAuth(deps.AccessTokens, http.HandlerFunc(deps.Status.GetOverview)))

	return mux
}
