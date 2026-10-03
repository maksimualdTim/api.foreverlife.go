package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"api.foreverlire.pro/internal/auth/model"
)

type Service struct {
	users                UserRepository
	activations          ActivationRepository
	refreshTokens        RefreshTokenRepository
	transactor           Transactor
	publicIDs            PublicIDGenerator
	accessTokens         AccessTokens
	legacyPasswordPepper string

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
	legacyPasswordPepper, defaultPhoneRegion, telegramBotUsername string,
) *Service {
	return &Service{
		users:                users,
		activations:          activations,
		refreshTokens:        refreshTokens,
		transactor:           transactor,
		publicIDs:            publicIDs,
		accessTokens:         accessTokens,
		legacyPasswordPepper: legacyPasswordPepper,
		defaultPhoneRegion:   defaultPhoneRegion,
		telegramBotUsername:  telegramBotUsername,
	}
}

type TokenPair struct {
	AccessToken           string
	RefreshToken          string
	TokenType             string
	AccessTokenExpiresIn  int64
	RefreshTokenExpiresIn int64
}

func (s *Service) createTokenPair(
	ctx context.Context,
	userID int64,
	lifetime time.Duration,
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
				Add(lifetime),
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
		AccessToken:           accessToken,
		RefreshToken:          refreshToken,
		TokenType:             "Bearer",
		AccessTokenExpiresIn:  AccessTokenExpiresIn(),
		RefreshTokenExpiresIn: int64(lifetime.Seconds()),
	}, nil
}

const (
	minSponsorSearchLength = 2
	sponsorSearchLimit     = 100
)

func (s *Service) SearchSponsors(
	ctx context.Context,
	search string,
) ([]model.SponsorSearchResult, error) {
	search = strings.TrimSpace(search)

	if len([]rune(search)) <
		minSponsorSearchLength {
		return []model.SponsorSearchResult{}, nil
	}

	results, err := s.users.SearchSponsors(
		ctx,
		search,
		digitsOnly(search),
		sponsorSearchLimit,
	)
	if err != nil {
		return nil, err
	}

	response := make(
		[]model.SponsorSearchResult,
		0,
		len(results),
	)

	for _, result := range results {
		response = append(
			response,
			model.SponsorSearchResult{
				ID:        result.ID,
				PublicID:  result.PublicID,
				Phone:     result.Phone,
				FirstName: result.FirstName,
				LastName:  result.LastName,
			},
		)
	}

	return response, nil
}

func digitsOnly(
	value string,
) string {
	var builder strings.Builder

	for _, r := range value {
		if r >= '0' && r <= '9' {
			builder.WriteRune(r)
		}
	}

	return builder.String()
}
