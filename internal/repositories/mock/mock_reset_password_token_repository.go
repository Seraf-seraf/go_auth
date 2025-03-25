package mock

import (
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
)

type ResetPasswordTokenRepository struct{}

func (m ResetPasswordTokenRepository) CreateResetPasswordToken(token *models.ResetPasswordToken) (*models.ResetPasswordToken, error) {
	//TODO implement me
	panic("implement me")
}

func (m ResetPasswordTokenRepository) FindResetPasswordToken(s string) (*models.ResetPasswordToken, error) {
	//TODO implement me
	panic("implement me")
}

func (m ResetPasswordTokenRepository) DeleteResetPasswordToken(token *models.ResetPasswordToken) error {
	//TODO implement me
	panic("implement me")
}

func (m ResetPasswordTokenRepository) DeleteUserTokens(user *models.User) error {
	//TODO implement me
	panic("implement me")
}
