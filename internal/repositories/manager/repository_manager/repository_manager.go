package repository_manager

import (
	"fmt"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/database"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/redis"
)

type RepositoryManager struct {
	RefreshTokenRepo       interfaces.RefreshTokenRepository
	ResetPasswordTokenRepo interfaces.ResetPasswordTokenRepository
	JwkRepo                interfaces.JwkRepository
	UserRepo               interfaces.UserRepository
	cfg                    *config.Config
}

func NewRepositoryManager(cfg *config.Config, db *database.Client, rdb *redis.Client) (*RepositoryManager, error) {
	refreshTokenRepo, err := repositories.NewRefreshTokenRepository(cfg, db.DB)
	if err != nil {
		return nil, fmt.Errorf("failed to create refresh token repository: %w", err)
	}

	resetPasswordTokenRepo, err := repositories.NewResetPasswordTokenRepository(db.DB)
	if err != nil {
		return nil, fmt.Errorf("failed to create reset password token repository: %w", err)
	}

	userRepo, err := repositories.NewUserRepository(db.DB)
	if err != nil {
		return nil, fmt.Errorf("failed to create user repository: %w", err)
	}

	jwkRepo, err := repositories.NewJwkRepository(cfg.Token, rdb)
	if err != nil {
		return nil, fmt.Errorf("failed to create jwk repository: %w", err)
	}

	return &RepositoryManager{
		RefreshTokenRepo:       refreshTokenRepo,
		ResetPasswordTokenRepo: resetPasswordTokenRepo,
		UserRepo:               userRepo,
		JwkRepo:                jwkRepo,
	}, nil
}
