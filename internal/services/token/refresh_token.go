package token

import (
	"context"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"time"
)

func (s *Service) CreateRefreshToken(
	ctx context.Context,
	user *models.User,
) (*models.RefreshToken, error) {
	now := time.Now()
	stringToken, err := s.createSecureStringToken(512)
	if err != nil {
		return nil, err
	}

	modelToken := &models.RefreshToken{
		UserID:    user.ID,
		Token:     stringToken,
		ExpiresAt: now.Add(s.cfg.Token.RefreshTTL).UTC(),
		CreatedAt: &now,
		User:      user,
	}

	modelToken, err = s.refreshTokenRepo.CreateRefreshToken(ctx, modelToken)
	if err != nil {
		return nil, err
	}

	err = s.refreshTokenRepo.DeleteOldestUserToken(ctx, user)
	if err != nil {
		return nil, err
	}

	return modelToken, nil
}

func (s *Service) DeleteRefreshToken(
	ctx context.Context,
	token *models.RefreshToken,
) error {
	return s.refreshTokenRepo.DeleteRefreshToken(ctx, token)
}

func (s *Service) GetValidRefreshToken(
	ctx context.Context,
	token string,
) (*models.RefreshToken, error) {
	refreshToken, err := s.refreshTokenRepo.FindRefreshToken(ctx, token)
	if err != nil {
		return nil, err
	}

	if refreshToken.ExpiresAt.Before(time.Now()) {
		return nil, models.ErrRefreshTokenExpired
	}

	return refreshToken, nil
}
