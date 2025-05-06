package repositories

import (
	"context"
	"errors"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/database"
	i "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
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
	refreshToken := &models.RefreshToken{}
	result := r.db.WithContext(ctx).
		Where(&models.RefreshToken{Token: token}).
		First(refreshToken)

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
	return r.db.WithContext(ctx).Delete(token).Error
}

func (r *refreshTokenRepository) DeleteOldestUserToken(
	ctx context.Context,
	user *models.User,
) error {
	return r.db.WithContext(ctx).Exec(`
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
	).Error
}

func (r *refreshTokenRepository) DeleteUserTokens(
	ctx context.Context,
	user *models.User,
) error {
	return r.db.WithContext(ctx).Exec(
		"DELETE FROM refresh_tokens where user_id = ?",
		user.ID,
	).Error
}

func (r *refreshTokenRepository) WithTx(tx *gorm.DB) i.RefreshTokenRepository {
	return &refreshTokenRepository{
		db:         tx,
		tokenLimit: r.tokenLimit,
	}
}
