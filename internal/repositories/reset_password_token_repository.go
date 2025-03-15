package repositories

import (
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
	"gorm.io/gorm"
)

type ResetPasswordTokenRepository interface {
	CreateResetPasswordToken(*models.ResetPasswordToken) (*models.ResetPasswordToken, error)
	FindResetPasswordToken(token string) (*models.ResetPasswordToken, error)
	DeleteResetPasswordToken(token string) error
}

type resetPasswordTokenRepository struct {
	db *gorm.DB
}

func NewResetPasswordTokenRepository(db *gorm.DB) (ResetPasswordTokenRepository, error) {
	return &resetPasswordTokenRepository{db: db}, nil
}

func (r *resetPasswordTokenRepository) CreateResetPasswordToken(*models.ResetPasswordToken) (*models.ResetPasswordToken, error) {
	return &models.ResetPasswordToken{}, nil
}

func (r *resetPasswordTokenRepository) FindResetPasswordToken(token string) (*models.ResetPasswordToken, error) {
	return &models.ResetPasswordToken{}, nil
}

func (r *resetPasswordTokenRepository) DeleteResetPasswordToken(token string) error {
	return nil
}
