package token

import (
	"context"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"time"
)

func (s *Service) NewResetPasswordToken(
	ctx context.Context,
	user *models.User,
) (*models.ResetPasswordToken, error) {
	now := time.Now()
	token, err := s.createSecureStringToken(512)
	if err != nil {
		return nil, err
	}

	tokenModel := &models.ResetPasswordToken{
		UserID:    user.ID,
		Token:     token,
		ExpiresAt: now.Add(s.cfg.Token.ResetPasswordTokenTTL).UTC(),
		CreatedAt: &now,
		User:      user,
	}

	tokenModel, err = s.resetPasswordTokenRepo.CreateResetPasswordToken(ctx, tokenModel)
	if err != nil {
		return nil, err
	}

	return tokenModel, nil
}

func (s *Service) FindResetPasswordToken(
	ctx context.Context,
	token string,
) (*models.ResetPasswordToken, error) {
	return s.resetPasswordTokenRepo.FindResetPasswordToken(ctx, token)
}

func (s *Service) DeleteResetPasswordToken(
	ctx context.Context,
	token *models.ResetPasswordToken,
) error {
	return s.resetPasswordTokenRepo.DeleteResetPasswordToken(ctx, token)
}
