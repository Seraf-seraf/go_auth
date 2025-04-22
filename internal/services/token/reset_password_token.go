package token

import (
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"time"
)

const (
	ResetPasswordTokenTtl = time.Minute * 10
)

func (s *Service) CreateResetPasswordToken(user *models.User) (*models.ResetPasswordToken, error) {
	now := time.Now()
	token, err := s.createSecureStringToken(512)
	if err != nil {
		return nil, err
	}

	tokenModel := &models.ResetPasswordToken{
		UserID:    user.ID,
		Token:     token,
		ExpiresAt: now.Add(ResetPasswordTokenTtl).UTC(),
		CreatedAt: &now,
		User:      user,
	}

	tokenModel, err = s.resetPasswordTokenRepo.CreateResetPasswordToken(tokenModel)
	if err != nil {
		return nil, err
	}

	return tokenModel, nil
}
