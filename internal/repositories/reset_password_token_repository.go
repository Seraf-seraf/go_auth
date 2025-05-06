package repositories

import (
	"context"
	"errors"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/database"
	i "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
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

func (r *resetPasswordTokenRepository) CreateResetPasswordToken(
	ctx context.Context,
	token *models.ResetPasswordToken,
) (*models.ResetPasswordToken, error) {
	if result := r.db.WithContext(ctx).Create(token); result.Error != nil {
		return nil, result.Error
	}

	return token, nil
}

func (r *resetPasswordTokenRepository) FindResetPasswordToken(
	ctx context.Context,
	token string,
) (*models.ResetPasswordToken, error) {
	resetPasswordToken := &models.ResetPasswordToken{}
	result := r.db.WithContext(ctx).
		Where(&models.ResetPasswordToken{Token: token}).
		First(resetPasswordToken)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, models.ErrResetPasswordTokenNotFound
		}

		return nil, result.Error
	}

	return resetPasswordToken, nil
}

func (r *resetPasswordTokenRepository) DeleteResetPasswordToken(
	ctx context.Context,
	token *models.ResetPasswordToken,
) error {
	return r.db.WithContext(ctx).Delete(token).Error
}

func (r *resetPasswordTokenRepository) DeleteUserTokens(
	ctx context.Context,
	user *models.User,
) error {
	return r.db.WithContext(ctx).
		Exec(`DELETE FROM reset_password_tokens WHERE user_id = ?`, user.ID).
		Error
}

func (r *resetPasswordTokenRepository) WithTx(tx *gorm.DB) i.ResetPasswordTokenRepository {
	return &resetPasswordTokenRepository{
		db: tx,
	}
}
