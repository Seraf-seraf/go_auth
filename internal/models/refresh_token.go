package models

import (
	"time"

	"google.golang.org/grpc/codes"

	pkgerrors "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/errors"
)

type RefreshToken struct {
	ID        uint       `gorm:"primarykey"`
	UserID    uint       `gorm:"not null"`
	Token     string     `gorm:"type:varchar(255);unique;not null"`
	ExpiresAt time.Time  `gorm:"type:datetime;not null"`
	CreatedAt *time.Time `gorm:"type:datetime"`
	User      *User      `gorm:"foreignkey:UserID;references:ID;onUpdate:CASCADE;onDelete:CASCADE"`
}

func (t *RefreshToken) GetUserID() (uint, error) {
	return t.UserID, nil
}

var (
	ErrRefreshTokenNotFound = pkgerrors.NewAuthError(codes.NotFound, "refreshToken не найден")
	ErrRefreshTokenExpired  = pkgerrors.NewAuthError(codes.Unauthenticated, "невалидный refreshToken")
)
