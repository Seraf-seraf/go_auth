package grpc_gateway

import (
	"context"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/errors"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/grpc_gateway/cors"
	auth2 "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/grpc_gateway/middleware/auth"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/grpc_gateway/middleware/throttle"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/redis"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/manager/repository_manager"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/auth"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/ping"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/user"
	a "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/auth"
	p "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/ping"
	u "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/user"
	"net/http"
)

func NewGatewayHandler(
	cfg *config.Config,
	redisClient *redis.Client,
	repositoryManager *repository_manager.RepositoryManager,
	tokenService *token.Service,
) (http.Handler, error) {
	ctx := context.Background()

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

	err = u.RegisterUserHandlerServer(ctx, handler, user.NewService(repositoryManager.UserRepo))
	if err != nil {
		return nil, err
	}

	return cors.NewCorsHandler().Handler(handler), nil
}
