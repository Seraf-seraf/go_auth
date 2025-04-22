package repositories

import (
	"errors"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	i "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/database"
	"gorm.io/gorm"
)

type resetPasswordTokenRepository struct {
	db *gorm.DB
}

func NewResetPasswordTokenRepository(db *gorm.DB) (i.ResetPasswordTokenRepository, error) {
	if db == nil {
		return nil, database.ErrGormIsNil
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
			return nil, models.ErrResetPasswordTokenNotFound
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
