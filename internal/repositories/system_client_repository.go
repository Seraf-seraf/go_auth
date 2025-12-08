package repositories

import (
	"context"
	"errors"
	"time"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gorm.io/gorm"
)

type SystemClientRepository struct {
	db *gorm.DB
}

func NewSystemClientRepository(db *gorm.DB) (interfaces.SystemClientRepository, error) {
	if db == nil {
		return nil, gorm.ErrInvalidDB
	}

	return &SystemClientRepository{db: db}, nil
}

func (r *SystemClientRepository) FindByClientID(ctx context.Context, clientID string) (*models.SystemClient, error) {
	var client models.SystemClient
	err := r.db.WithContext(ctx).Where("client_id = ?", clientID).Take(&client).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, models.ErrSystemClientNotFound
	}
	if err != nil {
		return nil, err
	}
	return &client, nil
}

func (r *SystemClientRepository) UpdateLastUsedAt(ctx context.Context, id uint, at time.Time) error {
	return r.db.WithContext(ctx).
		Model(&models.SystemClient{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"last_used_at": at,
			"updated_at":   at,
		}).Error
}
