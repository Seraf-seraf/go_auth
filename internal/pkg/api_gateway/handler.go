package api_gateway

import (
	"context"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/api_gateway/cors"
	auth2 "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/api_gateway/middleware/auth"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/api_gateway/middleware/throttle"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/errors"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/manager/repository_manager"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/auth"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/database"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/ping"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/redis"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/utils"
	a "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/auth"
	p "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/ping"
	"net/http"
)

func NewGatewayHandler(
	cfg *config.Config,
	db *database.Client,
	redisClient *redis.Client,
) (http.Handler, error) {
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
	if err != nil {
		return nil, err
	}

	throttleMiddleware, err := throttle.NewThrottleMiddleware(cfg, redisClient)
	if err != nil {
		return nil, err
	}

	authMiddleware, err := auth2.NewAuthMiddleware(cfg, redisClient, tokenService)
	if err != nil {
		return nil, err
	}

	handler := runtime.NewServeMux(
		runtime.WithMiddlewares(throttleMiddleware, authMiddleware),
		runtime.WithErrorHandler(errors.NewErrorHandler()),
	)

	err = a.RegisterAuthHandlerServer(ctx, handler, auth.NewService(tokenService, repositoryManager.UserRepo))
	if err != nil {
		return nil, err
	}

	err = p.RegisterPingHandlerServer(ctx, handler, &ping.Service{})
	if err != nil {
		return nil, err
	}

	return cors.NewCorsHandler().Handler(handler), nil
}
