package repository_manager

import (
	"fmt"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/database"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/redis"
)

type RepositoryManager struct {
	RefreshTokenRepo       interfaces.RefreshTokenRepository
	ResetPasswordTokenRepo interfaces.ResetPasswordTokenRepository
	BlackListTokenRepo     interfaces.BlackListTokenRepository
	UserRepo               interfaces.UserRepository
}

func NewRepositoryManager(db *database.Client, rdb *redis.Client) (*RepositoryManager, error) {
	refreshTokenRepo, err := repositories.NewRefreshTokenRepository(db.DB)
	if err != nil {
		return nil, fmt.Errorf("failed to create refresh token repository: %w", err)
	}

	resetPasswordTokenRepo, err := repositories.NewResetPasswordTokenRepository(db.DB)
	if err != nil {
		return nil, fmt.Errorf("failed to create reset password token repository: %w", err)
	}

	blackListTokenRepo, err := repositories.NewBlackListTokenRepository(rdb)
	if err != nil {
		return nil, fmt.Errorf("failed to create blacklist token repository: %w", err)
	}

	userRepo, err := repositories.NewUserRepository(db.DB)
	if err != nil {
		return nil, fmt.Errorf("failed to create user repository: %w", err)
	}

	return &RepositoryManager{
		RefreshTokenRepo:       refreshTokenRepo,
		ResetPasswordTokenRepo: resetPasswordTokenRepo,
		BlackListTokenRepo:     blackListTokenRepo,
		UserRepo:               userRepo,
	}, nil
}
