package service

import (
	"context"
	"fmt"
	"time"

	"api.foreverlire.pro/internal/auth/model"
)

type Service struct {
	users         UserRepository
	activations   ActivationRepository
	refreshTokens RefreshTokenRepository
	transactor    Transactor
	publicIDs     PublicIDGenerator
	accessTokens  AccessTokens

	defaultPhoneRegion  string
	telegramBotUsername string
}

func NewService(
	users UserRepository,
	activations ActivationRepository,
	refreshTokens RefreshTokenRepository,
	transactor Transactor,
	publicIDs PublicIDGenerator,
	accessTokens AccessTokens,
	defaultPhoneRegion string,
	telegramBotUsername string,
) *Service {
	return &Service{
		users:               users,
		activations:         activations,
		refreshTokens:       refreshTokens,
		transactor:          transactor,
		publicIDs:           publicIDs,
		accessTokens:        accessTokens,
		defaultPhoneRegion:  defaultPhoneRegion,
		telegramBotUsername: telegramBotUsername,
	}
}

const refreshTokenLifetime = 30 * 24 * time.Hour

type TokenPair struct {
	AccessToken  string
	RefreshToken string
	TokenType    string
	ExpiresIn    int64
}

func (s *Service) createTokenPair(
	ctx context.Context,
	userID int64,
) (*TokenPair, error) {
	refreshToken, err := GenerateToken()
	if err != nil {
		return nil, fmt.Errorf(
			"generate refresh token: %w",
			err,
		)
	}

	_, err = s.refreshTokens.Create(
		ctx,
		model.CreateRefreshTokenParams{
			UserID: userID,
			TokenHash: HashToken(
				refreshToken,
			),
			ExpiresAt: time.Now().
				UTC().
				Add(refreshTokenLifetime),
		},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"create refresh token: %w",
			err,
		)
	}

	accessToken, err :=
		s.accessTokens.Generate(userID)
	if err != nil {
		return nil, fmt.Errorf(
			"generate access token: %w",
			err,
		)
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    AccessTokenExpiresIn(),
	}, nil
}
