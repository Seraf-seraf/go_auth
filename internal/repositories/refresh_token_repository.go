package repositories

import (
	"context"
	"errors"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	i "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/database"
	"gorm.io/gorm"
)

type refreshTokenRepository struct {
	db         *gorm.DB
	tokenLimit int
}

func NewRefreshTokenRepository(cfg *config.Config, db *gorm.DB) (i.RefreshTokenRepository, error) {
	if db == nil {
		return nil, database.ErrGormIsNil
	}

	return &refreshTokenRepository{
		db:         db,
		tokenLimit: cfg.Token.RefreshTokenLimit,
	}, nil
}

func (r *refreshTokenRepository) CreateRefreshToken(
	ctx context.Context,
	token *models.RefreshToken,
) (*models.RefreshToken, error) {
	if result := r.db.WithContext(ctx).Create(token); result.Error != nil {
		return nil, result.Error
	}

	return token, nil
}

func (r *refreshTokenRepository) FindRefreshToken(
	ctx context.Context,
	token string,
) (*models.RefreshToken, error) {
	var refreshToken *models.RefreshToken

	result := r.db.WithContext(ctx).
		Where(&models.RefreshToken{Token: token}).
		First(&refreshToken)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, models.ErrRefreshTokenNotFound
		}

		return nil, result.Error
	}

	return refreshToken, nil
}

func (r *refreshTokenRepository) DeleteRefreshToken(
	ctx context.Context,
	token *models.RefreshToken,
) error {
	result := r.db.WithContext(ctx).Delete(token)
	if result.Error != nil {
		return result.Error
	}

	return nil
}

func (r *refreshTokenRepository) DeleteOldestUserToken(
	ctx context.Context,
	user *models.User,
) error {
	result := r.db.WithContext(ctx).Exec(`
		WITH tokens_to_delete AS (
			SELECT *
			FROM refresh_tokens
			WHERE user_id = ?
			ORDER BY created_at DESC
			OFFSET ?
		)
		DELETE FROM refresh_tokens
		USING tokens_to_delete
		WHERE refresh_tokens.id = tokens_to_delete.id`,
		user.ID, r.tokenLimit,
	)

	if result.Error != nil {
		return result.Error
	}

	return nil
}

func (r *refreshTokenRepository) DeleteUserTokens(
	ctx context.Context,
	user *models.User,
) error {
	result := r.db.WithContext(ctx).Exec(
		"DELETE FROM refresh_tokens where user_id = ?",
		user.ID,
	)

	if result.Error != nil {
		return result.Error
	}

	return nil
}
