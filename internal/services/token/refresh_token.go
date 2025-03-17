package token

import (
	"fmt"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
	"time"
)

const (
	RefreshTokenTtl = time.Hour * 24 * 30
)

func (s *Service) CreateRefreshToken(user *models.User) (*models.RefreshToken, error) {
	now := time.Now()
	token, err := s.createToken()
	if err != nil {
		return nil, err
	}

	tokenModel := &models.RefreshToken{
		UserID:    user.ID,
		Token:     token,
		ExpiresAt: now.Add(RefreshTokenTtl),
		CreatedAt: &now,
		User:      user,
	}

	tokenModel, err = s.refreshTokenRepo.CreateRefreshToken(tokenModel)
	if err != nil {
		return nil, fmt.Errorf("ошибка при создании токена: %w", err)
	}

	return tokenModel, s.refreshTokenRepo.DeleteOldestUserToken(user)
}

func (s *Service) createToken() (string, error) {
	signedToken, err := s.generateSecureToken(32)
	if err != nil {
		return "", fmt.Errorf("ошибка при генерации токена: %w", err)
	}

	return signedToken, nil
}

func (s *Service) DeleteUserTokens(user *models.User) error {
	err := s.refreshTokenRepo.DeleteUserTokens(user)
	if err != nil {
		return fmt.Errorf("ошибка при удалении токенов: %w", err)
	}

	return nil
}

func (s *Service) DeleteRefreshToken(token *models.RefreshToken) error {
	err := s.refreshTokenRepo.DeleteRefreshToken(token)
	if err != nil {
		return fmt.Errorf("ошибка при удалении токена: %w", err)
	}

	return nil
}

func (s *Service) GetValidRefreshToken(token string) (*models.RefreshToken, error) {
	refreshToken, err := s.refreshTokenRepo.FindRefreshToken(token)
	if err != nil {
		return nil, fmt.Errorf("ошибка при получении токена: %w", err)
	}

	if refreshToken == nil {
		return nil, nil
	}

	if refreshToken.ExpiresAt.Before(time.Now()) {
		return nil, nil
	}

	return refreshToken, nil
}
