package token

import (
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
	"time"
)

const (
	RefreshTokenTtl = time.Hour * 24 * 30
)

func (s *Service) CreateRefreshToken(user *models.User) (*models.RefreshToken, error) {
	now := time.Now()
	stringToken, err := s.createSecureStringToken(512)
	if err != nil {
		return nil, err
	}

	modelToken := &models.RefreshToken{
		UserID:    user.ID,
		Token:     stringToken,
		ExpiresAt: now.Add(RefreshTokenTtl),
		CreatedAt: &now,
		User:      user,
	}

	modelToken, err = s.refreshTokenRepo.CreateRefreshToken(modelToken)
	if err != nil {
		return nil, err
	}

	return modelToken, s.refreshTokenRepo.DeleteOldestUserToken(user)
}

func (s *Service) DeleteUserTokens(user *models.User) error {
	err := s.refreshTokenRepo.DeleteUserTokens(user)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) DeleteRefreshToken(token *models.RefreshToken) error {
	err := s.refreshTokenRepo.DeleteRefreshToken(token)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) GetValidRefreshToken(token string) (*models.RefreshToken, error) {
	refreshToken, err := s.refreshTokenRepo.FindRefreshToken(token)
	if err != nil {
		return nil, err
	}

	if refreshToken == nil || refreshToken.ExpiresAt.Before(time.Now()) {
		return nil, nil
	}

	return refreshToken, nil
}
