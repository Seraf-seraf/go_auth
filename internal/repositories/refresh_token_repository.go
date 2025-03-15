package repositories

import (
	"errors"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
	"gorm.io/gorm"
)

type RefreshTokenRepository interface {
	CreateRefreshToken(*models.RefreshToken) (*models.RefreshToken, error)
	FindRefreshToken(token string) (*models.RefreshToken, error)
	DeleteRefreshToken(*models.RefreshToken) error
}

type refreshTokenRepository struct {
	db *gorm.DB
}

func NewRefreshTokenRepository(db *gorm.DB) (RefreshTokenRepository, error) {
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
			return refreshToken, nil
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
