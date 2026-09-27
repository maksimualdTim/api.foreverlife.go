package handler

import (
	"net/http"
	"time"

	"api.foreverlire.pro/internal/auth/service"
	"api.foreverlire.pro/internal/config"
)

const (
	AccessTokenCookieName  = "access_token"
	RefreshTokenCookieName = "refresh_token"
)

func setAuthCookies(
	w http.ResponseWriter,
	result *service.TokenPair,
	config config.Config,
) {
	http.SetCookie(
		w,
		&http.Cookie{
			Name:     AccessTokenCookieName,
			Value:    result.AccessToken,
			Path:     "/",
			Domain:   config.Cookie.Domain,
			MaxAge:   int(result.AccessTokenExpiresIn),
			HttpOnly: true,
			Secure:   config.Cookie.Secure,
			SameSite: config.Cookie.SameSite,
		},
	)

	http.SetCookie(
		w,
		&http.Cookie{
			Name:     RefreshTokenCookieName,
			Value:    result.RefreshToken,
			Path:     "/",
			Domain:   config.Cookie.Domain,
			MaxAge:   int(result.RefreshTokenExpiresIn),
			HttpOnly: true,
			Secure:   config.Cookie.Secure,
			SameSite: config.Cookie.SameSite,
		},
	)
}

func clearAuthCookies(
	w http.ResponseWriter,
	config config.Config,
) {
	http.SetCookie(
		w,
		&http.Cookie{
			Name:     AccessTokenCookieName,
			Value:    "",
			Path:     "/",
			Domain:   config.Cookie.Domain,
			MaxAge:   -1,
			Expires:  time.Unix(1, 0),
			HttpOnly: true,
			Secure:   config.Cookie.Secure,
			SameSite: config.Cookie.SameSite,
		},
	)

	http.SetCookie(
		w,
		&http.Cookie{
			Name:     RefreshTokenCookieName,
			Value:    "",
			Path:     "/api/v1/auth",
			Domain:   config.Cookie.Domain,
			MaxAge:   -1,
			Expires:  time.Unix(1, 0),
			HttpOnly: true,
			Secure:   config.Cookie.Secure,
			SameSite: config.Cookie.SameSite,
		},
	)
}
