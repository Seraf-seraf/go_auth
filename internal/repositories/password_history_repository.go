package repositories

import (
	"context"
	"time"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/database"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gorm.io/gorm"
)

type passwordHistoryRepository struct {
	db *gorm.DB
}

func NewPasswordHistoryRepository(db *gorm.DB) (interfaces.PasswordHistoryRepository, error) {
	if db == nil {
		return nil, database.ErrGormIsNil
	}

	return &passwordHistoryRepository{db: db}, nil
}

func (r *passwordHistoryRepository) SavePasswordHash(
	ctx context.Context,
	userID uint,
	passwordHash string,
	expiresAt time.Time,
) error {
	entry := &models.PasswordHistory{
		UserID:       userID,
		PasswordHash: passwordHash,
		ExpiresAt:    expiresAt,
	}

	return r.db.WithContext(ctx).Create(entry).Error
}

func (r *passwordHistoryRepository) GetLatestPasswords(
	ctx context.Context,
	userID uint,
	limit int,
) ([]*models.PasswordHistory, error) {
	var history []*models.PasswordHistory
	query := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	if err := query.Find(&history).Error; err != nil {
		return nil, err
	}

	return history, nil
}

func (r *passwordHistoryRepository) TrimPasswordHistory(
	ctx context.Context,
	userID uint,
	limit int,
) error {
	if limit <= 0 {
		return nil
	}

	return r.db.WithContext(ctx).Exec(`
		DELETE FROM passwords_history
		WHERE id IN (
			SELECT id FROM passwords_history
			WHERE user_id = ?
			ORDER BY created_at DESC, id DESC
			OFFSET ?
		)`, userID, limit).Error
}
