package repositories

import (
	"errors"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type RefreshTokenRepository interface {
	CreateRefreshToken(*models.RefreshToken) (*models.RefreshToken, error)
	FindRefreshToken(token string) (*models.RefreshToken, error)
	DeleteRefreshToken(*models.RefreshToken) error
	DeleteOldestUserToken(*models.User) error
	DeleteUserTokens(*models.User) error
}

const LimitRefreshTokens = 3

type refreshTokenRepository struct {
	db *gorm.DB
}

func NewRefreshTokenRepository(db *gorm.DB) (RefreshTokenRepository, error) {
	if db == nil {
		return nil, status.Error(codes.Unimplemented, "не инициализирован клиент gorm")
	}

	return &refreshTokenRepository{db: db}, nil
}

func (r *refreshTokenRepository) CreateRefreshToken(token *models.RefreshToken) (*models.RefreshToken, error) {
	if result := r.db.Create(token); result.Error != nil {
		return nil, result.Error
	}

	return token, nil
}

func (r *refreshTokenRepository) FindRefreshToken(token string) (*models.RefreshToken, error) {
	var refreshToken *models.RefreshToken

	if result := r.db.Where(&models.RefreshToken{Token: token}).First(&refreshToken); result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, result.Error
	}

	return refreshToken, nil
}

func (r *refreshTokenRepository) DeleteRefreshToken(token *models.RefreshToken) error {
	if result := r.db.Unscoped().Delete(token); result.Error != nil {
		return result.Error
	}

	return nil
}

func (r *refreshTokenRepository) DeleteOldestUserToken(user *models.User) error {
	result := r.db.Exec(`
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
		user.ID, LimitRefreshTokens,
	)

	if result.Error != nil {
		return result.Error
	}

	return nil
}

func (r *refreshTokenRepository) DeleteUserTokens(user *models.User) error {
	result := r.db.Exec(
		"DELETE FROM refresh_tokens where user_id = ?",
		user.ID,
	)

	if result.Error != nil {
		return result.Error
	}

	return nil
}
