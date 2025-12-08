package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/database"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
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
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrUserNotFound
		}
		return nil, err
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
	if result := r.db.WithContext(ctx).Model(&user).Select("*").Updates(user); result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, models.ErrUserNotFound
		}

		var pgErr *pgconn.PgError
		if errors.As(result.Error, &pgErr) && pgErr.Code == "23505" {
			return nil, models.ErrEmailAlreadyExists
		}

		return nil, result.Error
	}

	return user, nil
}

func (r *userRepository) SoftDeleteUser(
	ctx context.Context,
	user *models.User,
) error {
	return r.db.WithContext(ctx).Delete(user).Error
}

func (r *userRepository) ForceDeleteUser(
	ctx context.Context,
	user *models.User,
) error {
	return r.db.WithContext(ctx).Unscoped().Delete(user).Error
}

func (r *userRepository) FindById(
	ctx context.Context,
	id uint,
) (*models.User, error) {
	user := &models.User{}
	if result := r.db.WithContext(ctx).First(user, id); result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, models.ErrUserNotFound
		}

		return nil, result.Error
	}

	return user, nil
}

func (r *userRepository) WithTx(tx *gorm.DB) interfaces.UserRepository {
	return &userRepository{db: tx}
}
