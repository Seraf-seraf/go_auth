package repository_manager

import (
	"fmt"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/database"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/redis"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/repositories"
)

type RepositoryManager struct {
	RefreshTokenRepo       repositories.RefreshTokenRepository
	ResetPasswordTokenRepo repositories.ResetPasswordTokenRepository
	BlackListTokenRepo     repositories.BlackListTokenRepository
	UserRepo               repositories.UserRepository
}

func NewRepositoryManager(db *database.DBClient, rdb *redis.Client) (*RepositoryManager, error) {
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
