package models

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Email    string `gorm:"type:varchar(255);unique;not null"`
	Password string `gorm:"type:text;not null"`
}

var (
	ErrUserNotFound       = status.Error(codes.NotFound, "пользователь не найден")
	ErrEmailAlreadyExists = status.Error(codes.AlreadyExists, "пользователь с таким email уже зарегистрирован")
	ErrInvalidCredentials = status.Error(codes.InvalidArgument, "неверный email или пароль")
	ErrUnauthenticated    = status.Error(codes.Unauthenticated, "требуется авторизация")
)
