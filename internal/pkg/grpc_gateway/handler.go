package grpc_gateway

import (
	"context"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/database"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/errors"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/grpc_gateway/cors"
	auth2 "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/grpc_gateway/middleware/auth"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/grpc_gateway/middleware/metrics"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/redis"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/manager"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/domain/passwordhistory"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/domain/token"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/grpc/auth"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/grpc/ping"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/grpc/systeminternal"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/grpc/user"
	a "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/v1/auth"
	p "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/v1/ping"
	si "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/v1/system_internal"
	u "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/v1/user"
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

	mtr, err := metrics.New()
	if err != nil {
		return nil, err
	}

	authMiddleware, err := auth2.New(deps.Config, deps.RedisClient, deps.TokenService, deps.RepositoryMgr.UserRepo)
	if err != nil {
		return nil, err
	}

	handler := runtime.NewServeMux(
		runtime.WithMiddlewares(mtr, authMiddleware),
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

	systemService, err := systeminternal.NewService(
		deps.Config,
		deps.RepositoryMgr.SystemClientRepo,
		deps.RepositoryMgr.UserRepo,
		deps.TokenService,
		deps.PasswordHistoryService,
	)
	if err != nil {
		return nil, err
	}

	err = si.RegisterSystemInternalHandlerServer(ctx, handler, systemService)
	if err != nil {
		return nil, err
	}

	api := cors.NewCorsHandler().Handler(handler)

	mux := http.NewServeMux()
	mux.Handle("/", api)
	mux.Handle("/metrics", promhttp.Handler())

	return mux, nil
}
