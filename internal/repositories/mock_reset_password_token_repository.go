package repositories

import (
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
)

type MockResetPasswordTokenRepository struct{}

func (m MockResetPasswordTokenRepository) CreateResetPasswordToken(token *models.ResetPasswordToken) (*models.ResetPasswordToken, error) {
	//TODO implement me
	panic("implement me")
}

func (m MockResetPasswordTokenRepository) FindResetPasswordToken(s string) (*models.ResetPasswordToken, error) {
	//TODO implement me
	panic("implement me")
}

func (m MockResetPasswordTokenRepository) DeleteResetPasswordToken(token *models.ResetPasswordToken) error {
	//TODO implement me
	panic("implement me")
}

func (m MockResetPasswordTokenRepository) DeleteUserTokens(user *models.User) error {
	//TODO implement me
	panic("implement me")
}
