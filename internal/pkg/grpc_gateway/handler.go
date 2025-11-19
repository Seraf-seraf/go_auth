package grpc_gateway

import (
	"context"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/database"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/errors"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/grpc_gateway/cors"
	auth2 "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/grpc_gateway/middleware/auth"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/redis"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/manager"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/auth"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/passwordhistory"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/ping"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/user"
	a "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/v2/gen/auth"
	p "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/v2/gen/ping"
	u "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/v2/gen/user"
)

type GatewayDependencies struct {
	Context                context.Context
	Config                 *config.Config
	DBClient               *database.Client
	RedisClient            *redis.Client
	RepositoryMgr          *manager.RepositoryManager
	TokenService           *token.Service
	PasswordHistoryService *passwordhistory.Service
}

func NewGatewayHandler(deps GatewayDependencies) (http.Handler, error) {
	ctx := deps.Context

	authMiddleware, err := auth2.NewAuthMiddleware(deps.Config, deps.RedisClient, deps.TokenService, deps.RepositoryMgr.UserRepo)
	if err != nil {
		return nil, err
	}

	handler := runtime.NewServeMux(
		runtime.WithMiddlewares(authMiddleware),
		runtime.WithErrorHandler(errors.NewErrorHandler()),
	)

	authService := auth.NewAuthService(
		deps.TokenService,
		deps.RepositoryMgr.UserRepo,
		deps.DBClient,
		deps.PasswordHistoryService,
	)

	err = a.RegisterAuthHandlerServer(ctx, handler, authService)
	if err != nil {
		return nil, err
	}

	err = p.RegisterPingHandlerServer(ctx, handler, &ping.Service{})
	if err != nil {
		return nil, err
	}

	userService := user.NewUserService(
		deps.RepositoryMgr.UserRepo,
		deps.PasswordHistoryService,
		deps.RepositoryMgr.RefreshTokenRepo,
	)

	err = u.RegisterUserHandlerServer(ctx, handler, userService)
	if err != nil {
		return nil, err
	}

	return cors.NewCorsHandler().Handler(handler), nil
}
