package repositories

import (
	"errors"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/database"
	"gorm.io/gorm"
)

type UserRepository interface {
	FindByEmail(string) (*models.User, error)
	CreateUser(*models.User) (*models.User, error)
	UpdateUser(*models.User) (*models.User, error)
	SoftDeleteUser(*models.User) error
	ForceDeleteUser(*models.User) error
	FindById(uint) (*models.User, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) (UserRepository, error) {
	if db == nil {
		return nil, database.ErrGormIsNil
	}

	return &userRepository{db: db}, nil
}

func (r *userRepository) FindByEmail(email string) (*models.User, error) {
	var user *models.User

	if result := r.db.Where(&models.User{Email: email}).First(&user); result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, models.ErrUserNotFound
		}

		return nil, result.Error
	}

	return user, nil
}

func (r *userRepository) CreateUser(user *models.User) (*models.User, error) {
	if result := r.db.Create(user); result.Error != nil {
		return nil, result.Error
	}

	return user, nil
}

func (r *userRepository) UpdateUser(user *models.User) (*models.User, error) {
	if result := r.db.Save(user); result.Error != nil {
		return nil, result.Error
	}

	return user, nil
}

func (r *userRepository) SoftDeleteUser(user *models.User) error {
	if result := r.db.Delete(user); result.Error != nil {
		return result.Error
	}

	return nil
}

func (r *userRepository) ForceDeleteUser(user *models.User) error {
	if result := r.db.Unscoped().Delete(user); result.Error != nil {
		return result.Error
	}

	return nil
}

func (r *userRepository) FindById(id uint) (*models.User, error) {
	var user *models.User

	if result := r.db.Where("id = ?", id).First(&user); result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, models.ErrUserNotFound
		}

		return nil, result.Error
	}

	return user, nil
}
