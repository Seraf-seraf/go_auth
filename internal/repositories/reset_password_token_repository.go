package repositories

import (
	"errors"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type ResetPasswordTokenRepository interface {
	CreateResetPasswordToken(*models.ResetPasswordToken) (*models.ResetPasswordToken, error)
	FindResetPasswordToken(string) (*models.ResetPasswordToken, error)
	DeleteResetPasswordToken(*models.ResetPasswordToken) error
	DeleteUserTokens(*models.User) error
}

type resetPasswordTokenRepository struct {
	db *gorm.DB
}

func NewResetPasswordTokenRepository(db *gorm.DB) (ResetPasswordTokenRepository, error) {
	if db == nil {
		return nil, status.Error(codes.Unimplemented, "не инициализирован клиент gorm")
	}

	return &resetPasswordTokenRepository{db: db}, nil
}

func (r *resetPasswordTokenRepository) CreateResetPasswordToken(token *models.ResetPasswordToken) (*models.ResetPasswordToken, error) {
	if result := r.db.Create(token); result.Error != nil {
		return nil, result.Error
	}

	return token, nil
}

func (r *resetPasswordTokenRepository) FindResetPasswordToken(token string) (*models.ResetPasswordToken, error) {
	var resetPasswordToken *models.ResetPasswordToken

	if result := r.db.Where(&models.ResetPasswordToken{Token: token}).First(&resetPasswordToken); result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, result.Error
	}

	return resetPasswordToken, nil
}

func (r *resetPasswordTokenRepository) DeleteResetPasswordToken(token *models.ResetPasswordToken) error {
	if result := r.db.Delete(token); result.Error != nil {
		return result.Error
	}

	return nil
}

func (r *resetPasswordTokenRepository) DeleteUserTokens(user *models.User) error {
	result := r.db.Exec(`DELETE FROM reset_password_tokens WHERE user_id = ?`, user.ID)

	if result.Error != nil {
		return result.Error
	}

	return nil
}
