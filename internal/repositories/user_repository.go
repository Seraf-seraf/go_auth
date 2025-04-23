package repositories

import (
	"context"
	"errors"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/database"
	"gorm.io/gorm"
)

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) (interfaces.UserRepository, error) {
	if db == nil {
		return nil, database.ErrGormIsNil
	}

	return &userRepository{db: db}, nil
}

func (r *userRepository) FindByEmail(
	ctx context.Context,
	email string,
) (*models.User, error) {
	user := &models.User{}

	result := r.db.WithContext(ctx).Where("email = ?", email).First(user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, models.ErrUserNotFound
		}
		return nil, result.Error
	}

	return user, nil
}

func (r *userRepository) CreateUser(
	ctx context.Context,
	user *models.User,
) (*models.User, error) {
	if result := r.db.WithContext(ctx).Create(user); result.Error != nil {
		return nil, result.Error
	}

	return user, nil
}

func (r *userRepository) UpdateUser(
	ctx context.Context,
	user *models.User,
) (*models.User, error) {
	if result := r.db.WithContext(ctx).Save(user); result.Error != nil {
		return nil, result.Error
	}

	return user, nil
}

func (r *userRepository) SoftDeleteUser(
	ctx context.Context,
	user *models.User,
) error {
	if result := r.db.WithContext(ctx).Delete(user); result.Error != nil {
		return result.Error
	}

	return nil
}

func (r *userRepository) ForceDeleteUser(
	ctx context.Context,
	user *models.User,
) error {
	result := r.db.WithContext(ctx).Unscoped().Delete(user)
	if result.Error != nil {
		return result.Error
	}

	return nil
}

func (r *userRepository) FindById(
	ctx context.Context,
	id uint,
) (*models.User, error) {
	user := &models.User{}

	result := r.db.WithContext(ctx).First(user, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, models.ErrUserNotFound
		}

		return nil, result.Error
	}

	return user, nil
}
