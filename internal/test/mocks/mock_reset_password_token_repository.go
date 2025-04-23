package mock

import (
	"context"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token"
	"time"
)

type ResetPasswordTokenRepository struct {
	interfaces.ResetPasswordTokenRepository
}

func NewResetPasswordTokenRepository() interfaces.ResetPasswordTokenRepository {
	return &ResetPasswordTokenRepository{}
}

func (r *ResetPasswordTokenRepository) CreateResetPasswordToken(
	_ context.Context,
	t *models.ResetPasswordToken,
) (*models.ResetPasswordToken, error) {
	return t, nil
}

func (r *ResetPasswordTokenRepository) FindResetPasswordToken(
	_ context.Context,
	t string,
) (*models.ResetPasswordToken, error) {
	someUser := &models.User{}

	return &models.ResetPasswordToken{
		ID:        5,
		UserID:    someUser.ID,
		Token:     t,
		ExpiresAt: time.Now().Add(token.ResetPasswordTokenTtl),
		CreatedAt: nil,
		User:      someUser,
	}, nil
}

func (r *ResetPasswordTokenRepository) DeleteResetPasswordToken(
	_ context.Context,
	_ *models.ResetPasswordToken,
) error {
	return nil
}

func (r *ResetPasswordTokenRepository) DeleteUserTokens(
	_ context.Context,
	_ *models.User,
) error {
	return nil
}
