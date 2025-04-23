package interfaces

import (
	"context"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/auth"
)

type BlackListTokenRepository interface {
	AddToken(context.Context, string) error
	IsBlocked(context.Context, string) (bool, error)
}

type RefreshTokenRepository interface {
	CreateRefreshToken(context.Context, *models.RefreshToken) (*models.RefreshToken, error)
	FindRefreshToken(context.Context, string) (*models.RefreshToken, error)
	DeleteRefreshToken(context.Context, *models.RefreshToken) error
	DeleteOldestUserToken(context.Context, *models.User) error
	DeleteUserTokens(context.Context, *models.User) error
}

type ResetPasswordTokenRepository interface {
	CreateResetPasswordToken(context.Context, *models.ResetPasswordToken) (*models.ResetPasswordToken, error)
	FindResetPasswordToken(context.Context, string) (*models.ResetPasswordToken, error)
	DeleteResetPasswordToken(context.Context, *models.ResetPasswordToken) error
	DeleteUserTokens(context.Context, *models.User) error
}

type UserRepository interface {
	FindByEmail(context.Context, string) (*models.User, error)
	CreateUser(context.Context, *models.User) (*models.User, error)
	UpdateUser(context.Context, *models.User) (*models.User, error)
	SoftDeleteUser(context.Context, *models.User) error
	ForceDeleteUser(context.Context, *models.User) error
	FindById(context.Context, uint) (*models.User, error)
}

type JwkRepository interface {
	SaveJwk(context.Context, *auth.JWK) error
	GetJwkSet(context.Context) ([]*auth.JWK, error)
}
