package service

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const accessTokenLifetime = 15 * time.Minute

var ErrInvalidAccessToken = errors.New("invalid access token")

type AccessTokenGenerator struct {
	secret []byte
}

func NewAccessTokenGenerator(
	secret string,
) *AccessTokenGenerator {
	return &AccessTokenGenerator{
		secret: []byte(secret),
	}
}

func (g *AccessTokenGenerator) Generate(
	userID int64,
) (string, error) {
	now := time.Now().UTC()

	claims := jwt.RegisteredClaims{
		Subject: strconv.FormatInt(
			userID,
			10,
		),
		IssuedAt: jwt.NewNumericDate(
			now,
		),
		ExpiresAt: jwt.NewNumericDate(
			now.Add(accessTokenLifetime),
		),
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	signedToken, err := token.SignedString(
		g.secret,
	)
	if err != nil {
		return "", fmt.Errorf(
			"sign access token: %w",
			err,
		)
	}

	return signedToken, nil
}

func AccessTokenExpiresIn() int64 {
	return int64(
		accessTokenLifetime.Seconds(),
	)
}

func (g *AccessTokenGenerator) Parse(
	rawToken string,
) (int64, error) {
	token, err := jwt.ParseWithClaims(
		rawToken,
		&jwt.RegisteredClaims{},
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, errors.New(
					"unexpected signing method",
				)
			}

			return g.secret, nil
		},
		jwt.WithValidMethods(
			[]string{
				jwt.SigningMethodHS256.Alg(),
			},
		),
	)
	if err != nil {
		return 0, ErrInvalidAccessToken
	}

	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok || !token.Valid {
		return 0, ErrInvalidAccessToken
	}

	userID, err := strconv.ParseInt(
		claims.Subject,
		10,
		64,
	)
	if err != nil || userID <= 0 {
		return 0, ErrInvalidAccessToken
	}

	return userID, nil
}
