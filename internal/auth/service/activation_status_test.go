package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"api.foreverlire.pro/internal/auth/model"
)

func TestService_ActivationStatus(
	t *testing.T,
) {
	t.Parallel()

	now := time.Now().UTC()
	verifiedAt := now.Add(-time.Minute)
	consumedAt := now.Add(-time.Minute)

	tests := []struct {
		name       string
		activation *model.TelegramActivation
		repoErr    error
		wantStatus model.ActivationStatus
		wantErr    error
	}{
		{
			name: "pending",
			activation: &model.TelegramActivation{
				ExpiresAt: now.Add(
					10 * time.Minute,
				),
			},
			wantStatus: model.ActivationStatusPending,
		},
		{
			name: "verified",
			activation: &model.TelegramActivation{
				ExpiresAt: now.Add(
					10 * time.Minute,
				),
				VerifiedAt: &verifiedAt,
			},
			wantStatus: model.ActivationStatusVerified,
		},
		{
			name: "expired",
			activation: &model.TelegramActivation{
				ExpiresAt: now.Add(
					-time.Minute,
				),
			},
			wantStatus: model.ActivationStatusExpired,
		},
		{
			name: "consumed",
			activation: &model.TelegramActivation{
				ExpiresAt: now.Add(
					10 * time.Minute,
				),
				VerifiedAt: &verifiedAt,
				ConsumedAt: &consumedAt,
			},
			wantErr: ErrInvalidExchangeToken,
		},
		{
			name:    "not found",
			repoErr: model.ErrActivationNotFound,
			wantErr: ErrInvalidExchangeToken,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				activations :=
					&fakeActivationRepository{
						findByExchangeTokenHashFn: func(
							ctx context.Context,
							hash []byte,
						) (*model.TelegramActivation, error) {
							return tt.activation, tt.repoErr
						},
					}

				service := newTestService(
					testServiceDeps{
						activations: activations,
					},
				)

				status, err :=
					service.ActivationStatus(
						context.Background(),
						"exchange-token",
					)

				if !errors.Is(
					err,
					tt.wantErr,
				) {
					t.Fatalf(
						"expected error %v, got %v",
						tt.wantErr,
						err,
					)
				}

				if status != tt.wantStatus {
					t.Fatalf(
						"expected status %q, got %q",
						tt.wantStatus,
						status,
					)
				}
			},
		)
	}
}

func TestService_ActivationStatus_EmptyToken(
	t *testing.T,
) {
	t.Parallel()

	service := newTestService(
		testServiceDeps{},
	)

	_, err := service.ActivationStatus(
		context.Background(),
		"   ",
	)

	if !errors.Is(
		err,
		ErrInvalidExchangeToken,
	) {
		t.Fatalf(
			"expected ErrInvalidExchangeToken, got %v",
			err,
		)
	}
}
