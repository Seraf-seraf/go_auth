package models

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Email                  string `gorm:"type:varchar(255);unique;not null"`
	Password               string `gorm:"type:text;not null"`
	CanForceUpdatePassword bool   `gorm:"not null"`
	IsActive               bool   `gorm:"not null"`
}

var (
	ErrUserNotFound       = status.Error(codes.NotFound, "пользователь не найден")
	ErrEmailAlreadyExists = status.Error(codes.AlreadyExists, "email занят")
	ErrInvalidCredentials = status.Error(codes.Unauthenticated, "неверный email или пароль")
	ErrUnauthenticated    = status.Error(codes.Unauthenticated, "требуется авторизация")
	ErrUserIsNotActivated = status.Error(codes.PermissionDenied, "требуется активация пользователя")
)
