package api_gateway

import (
	"context"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/repositories/manager/repository_manager"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/auth"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/database"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/ping"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/redis"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/token"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/utils"
	a "gitlab.event-horizon.systems/serafim/sso_grpc_definitions/gen/auth"
	p "gitlab.event-horizon.systems/serafim/sso_grpc_definitions/gen/ping"
)

func NewGatewayHandler(
	cfg *config.Config,
	db *database.Client,
	redisClient *redis.Client,
) (*runtime.ServeMux, error) {
	ctx := context.Background()

	repositoryManager, err := repository_manager.NewRepositoryManager(db, redisClient)
	if err != nil {
		return nil, err
	}

	privateKey, publicKey, err := utils.ParsePemKeys(cfg.Jwt.PrivateKeyPath, cfg.Jwt.PublicKeyPath)
	if err != nil {
		return nil, err
	}

	tokenService, err := token.NewTokenService(
		cfg,
		repositoryManager.RefreshTokenRepo,
		repositoryManager.ResetPasswordTokenRepo,
		repositoryManager.BlackListTokenRepo,
		privateKey,
		publicKey,
	)

	mux := runtime.NewServeMux()
	err = a.RegisterAuthHandlerServer(ctx, mux, auth.NewService(tokenService, repositoryManager.UserRepo))
	if err != nil {
		return nil, err
	}

	err = p.RegisterPingHandlerServer(ctx, mux, &ping.Service{})
	if err != nil {
		return nil, err
	}

	return mux, nil
}
