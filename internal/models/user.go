package models

import (
	"time"

	"google.golang.org/grpc/codes"
	"gorm.io/gorm"

	pkgerrors "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/errors"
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
	ErrUserNotFound       = pkgerrors.NewAuthError(codes.NotFound, "пользователь не найден")
	ErrEmailAlreadyExists = pkgerrors.NewAuthError(codes.AlreadyExists, "email занят")
	ErrInvalidCredentials = pkgerrors.NewAuthError(codes.Unauthenticated, "неверный email или пароль")
	ErrUnauthenticated    = pkgerrors.NewAuthError(codes.Unauthenticated, "требуется авторизация")
	ErrUserIsNotActivated = pkgerrors.NewChangePasswordError(codes.PermissionDenied, "требуется активация пользователя")
	ErrPasswordExpired    = pkgerrors.NewChangePasswordError(codes.Unauthenticated, "пароль истёк, требуется смена пароля")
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
