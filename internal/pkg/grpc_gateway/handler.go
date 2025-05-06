package grpc_gateway

import (
	"context"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/database"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/errors"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/grpc_gateway/cors"
	auth2 "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/grpc_gateway/middleware/auth"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/grpc_gateway/middleware/throttle"
	m "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/mailer"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/redis"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/manager"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/auth"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/ping"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/user"
	a "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/auth"
	p "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/ping"
	u "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/user"
	"net/http"
)

type GatewayDependencies struct {
	Context       context.Context
	Config        *config.Config
	DBClient      *database.Client
	RedisClient   *redis.Client
	RepositoryMgr *manager.RepositoryManager
	TokenService  *token.Service
	Mailer        m.MailSender
}

func NewGatewayHandler(deps GatewayDependencies) (http.Handler, error) {
	ctx := deps.Context

	throttleMiddleware, err := throttle.NewThrottleMiddleware(deps.Config, deps.RedisClient)
	if err != nil {
		return nil, err
	}

	authMiddleware, err := auth2.NewAuthMiddleware(deps.Config, deps.RedisClient, deps.TokenService)
	if err != nil {
		return nil, err
	}

	handler := runtime.NewServeMux(
		runtime.WithMiddlewares(throttleMiddleware, authMiddleware),
		runtime.WithErrorHandler(errors.NewErrorHandler()),
	)

	err = a.RegisterAuthHandlerServer(
		ctx, handler, auth.NewAuthService(deps.TokenService, deps.RepositoryMgr.UserRepo, deps.DBClient, deps.Mailer),
	)
	if err != nil {
		return nil, err
	}

	err = p.RegisterPingHandlerServer(ctx, handler, &ping.Service{})
	if err != nil {
		return nil, err
	}

	err = u.RegisterUserHandlerServer(ctx, handler, user.NewUserService(deps.RepositoryMgr.UserRepo))
	if err != nil {
		return nil, err
	}

	addHandleFunctions(handler)

	return cors.NewCorsHandler().Handler(handler), nil
}

func addHandleFunctions(mux *runtime.ServeMux) error {
	// страница с формой ввода
	err := mux.HandlePath(http.MethodGet, "/api/v1/reset_password", auth.ResetPasswordPage)
	if err != nil {
		return err
	}

	return nil
}
