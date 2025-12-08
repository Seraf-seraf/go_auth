package interfaces

import (
	"context"
	"time"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/v1/auth"
	"gorm.io/gorm"
)

type RefreshTokenRepository interface {
	CreateRefreshToken(context.Context, *models.RefreshToken) (*models.RefreshToken, error)
	FindRefreshToken(context.Context, string) (*models.RefreshToken, error)
	DeleteRefreshToken(context.Context, *models.RefreshToken) error
	DeleteOldestUserToken(context.Context, *models.User) error
	DeleteUserTokens(context.Context, *models.User) error
	WithTx(tx *gorm.DB) RefreshTokenRepository
}

type UserRepository interface {
	FindByEmail(context.Context, string) (*models.User, error)
	CreateUser(context.Context, *models.User) (*models.User, error)
	UpdateUser(context.Context, *models.User) (*models.User, error)
	FindById(context.Context, uint) (*models.User, error)
	SoftDeleteUser(context.Context, *models.User) error
	ForceDeleteUser(context.Context, *models.User) error
	WithTx(tx *gorm.DB) UserRepository
}

type JwkRepository interface {
	SaveJwk(context.Context, *auth.JWK) error
	GetJwkSet(context.Context) ([]*auth.JWK, error)
}

type PasswordHistoryRepository interface {
	SavePasswordHash(context.Context, uint, string, time.Time) error
	GetLatestPasswords(context.Context, uint, int) ([]*models.PasswordHistory, error)
	TrimPasswordHistory(context.Context, uint, int) error
}

type SystemClientRepository interface {
	FindByClientID(context.Context, string) (*models.SystemClient, error)
	UpdateLastUsedAt(context.Context, uint, time.Time) error
}
