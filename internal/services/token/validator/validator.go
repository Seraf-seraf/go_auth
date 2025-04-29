package validator

import (
	"context"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"time"
)

type Validator struct {
	refreshTokenRepo interfaces.RefreshTokenRepository
}

func NewValidator(refreshTokenRepo interfaces.RefreshTokenRepository) *Validator {
	return &Validator{
		refreshTokenRepo: refreshTokenRepo,
	}
}

func (v *Validator) ValidateRefreshToken(
	ctx context.Context,
	token string,
) (*models.RefreshToken, error) {
	refreshToken, err := v.refreshTokenRepo.FindRefreshToken(ctx, token)
	if err != nil {
		return nil, err
	}

	if refreshToken.ExpiresAt.Before(time.Now()) {
		return nil, models.ErrRefreshTokenExpired
	}

	return refreshToken, nil
}
