package interfaces

import "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"

type BlackListTokenRepository interface {
	AddToken(string) error
	IsBlocked(string) (bool, error)
}

type RefreshTokenRepository interface {
	CreateRefreshToken(*models.RefreshToken) (*models.RefreshToken, error)
	FindRefreshToken(string) (*models.RefreshToken, error)
	DeleteRefreshToken(*models.RefreshToken) error
	DeleteOldestUserToken(*models.User) error
	DeleteUserTokens(*models.User) error
}

type ResetPasswordTokenRepository interface {
	CreateResetPasswordToken(*models.ResetPasswordToken) (*models.ResetPasswordToken, error)
	FindResetPasswordToken(string) (*models.ResetPasswordToken, error)
	DeleteResetPasswordToken(*models.ResetPasswordToken) error
	DeleteUserTokens(*models.User) error
}

type UserRepository interface {
	FindByEmail(string) (*models.User, error)
	CreateUser(*models.User) (*models.User, error)
	UpdateUser(*models.User) (*models.User, error)
	SoftDeleteUser(*models.User) error
	ForceDeleteUser(*models.User) error
	FindById(uint) (*models.User, error)
}
