package auth

import (
	"net/http"

	"api.foreverlire.pro/internal/auth/handler"
	"api.foreverlire.pro/internal/httpx"
)

type AccessTokenParser interface {
	Parse(rawToken string) (int64, error)
}

func RequireAuth(
	tokens AccessTokenParser,
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(
		func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			cookie, err := r.Cookie(handler.AccessTokenCookieName)
			if err != nil || cookie.Value == "" {
				httpx.WriteError(
					w,
					http.StatusUnauthorized,
					"UNAUTHORIZED",
					"",
				)

				return
			}

			userID, err := tokens.Parse(cookie.Value)
			if err != nil {
				httpx.WriteError(
					w,
					http.StatusUnauthorized,
					"UNAUTHORIZED",
					"",
				)

				return
			}

			ctx := httpx.WithUserID(
				r.Context(),
				userID,
			)

			next.ServeHTTP(
				w,
				r.WithContext(ctx),
			)
		},
	)
}
