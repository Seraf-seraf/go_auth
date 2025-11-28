package models

import (
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Email                     string     `gorm:"type:varchar(255);unique;not null"`
	Password                  string     `gorm:"type:text;not null"`
	CanForceUpdatePassword    bool       `gorm:"not null"`
	IsActive                  bool       `gorm:"not null"`
	PasswordChangeDueAt       *time.Time `gorm:"type:timestamptz"`
	PasswordChangeAvailableAt *time.Time `gorm:"type:timestamptz"`
	PasswordLastChangedAt     *time.Time `gorm:"type:timestamptz"`
}

var (
	ErrUserNotFound       = status.Error(codes.NotFound, "пользователь не найден")
	ErrEmailAlreadyExists = status.Error(codes.AlreadyExists, "email занят")
	ErrInvalidCredentials = status.Error(codes.Unauthenticated, "неверный email или пароль")
	ErrUnauthenticated    = status.Error(codes.Unauthenticated, "требуется авторизация")
	ErrUserIsNotActivated = status.Error(codes.PermissionDenied, "требуется активация пользователя")
	ErrPasswordExpired    = status.Error(codes.Unauthenticated, "пароль истёк, требуется смена пароля")
)

func (u *User) UpdatePasswordSchedule(now time.Time, minAge, maxAge time.Duration) {
	available := now.Add(minAge)
	due := now.Add(maxAge)

	u.PasswordLastChangedAt = &now
	u.PasswordChangeAvailableAt = &available
	u.PasswordChangeDueAt = &due
	u.CanForceUpdatePassword = false
}

func (u *User) PasswordChangeAvailableTime(latest *PasswordHistory, minAge time.Duration) *time.Time {
	if u.PasswordChangeAvailableAt != nil {
		return u.PasswordChangeAvailableAt
	}

	if latest != nil {
		allowed := latest.CreatedAt.Add(minAge)
		return &allowed
	}

	return nil
}

func (u *User) PasswordChangeDueTime(latest *PasswordHistory) *time.Time {
	if u.PasswordChangeDueAt != nil {
		return u.PasswordChangeDueAt
	}

	if latest != nil {
		due := latest.ExpiresAt
		return &due
	}

	return nil
}
