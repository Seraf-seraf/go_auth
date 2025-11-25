package manager

import (
	"fmt"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/database"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/redis"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
)

type RepositoryManager struct {
	RefreshTokenRepo    interfaces.RefreshTokenRepository
	JwkRepo             interfaces.JwkRepository
	UserRepo            interfaces.UserRepository
	PasswordHistoryRepo interfaces.PasswordHistoryRepository
	SystemClientRepo    interfaces.SystemClientRepository
	cfg                 *config.Config
}

func NewRepositoryManager(cfg *config.Config, db *database.Client, rdb *redis.Client) (*RepositoryManager, error) {
	refreshTokenRepo, err := repositories.NewRefreshTokenRepository(cfg, db.DB)
	if err != nil {
		return nil, fmt.Errorf("failed to create refresh token repository: %w", err)
	}

	userRepo, err := repositories.NewUserRepository(db.DB)
	if err != nil {
		return nil, fmt.Errorf("failed to create user repository: %w", err)
	}

	jwkRepo, err := repositories.NewJwkRepository(cfg.Token, rdb)
	if err != nil {
		return nil, fmt.Errorf("failed to create jwk repository: %w", err)
	}

	passwordHistoryRepo, err := repositories.NewPasswordHistoryRepository(db.DB)
	if err != nil {
		return nil, fmt.Errorf("failed to create password history repository: %w", err)
	}

	systemClientRepo, err := repositories.NewSystemClientRepository(db.DB)
	if err != nil {
		return nil, fmt.Errorf("failed to create system client repository: %w", err)
	}

	return &RepositoryManager{
		RefreshTokenRepo:    refreshTokenRepo,
		UserRepo:            userRepo,
		JwkRepo:             jwkRepo,
		PasswordHistoryRepo: passwordHistoryRepo,
		SystemClientRepo:    systemClientRepo,
	}, nil
}
