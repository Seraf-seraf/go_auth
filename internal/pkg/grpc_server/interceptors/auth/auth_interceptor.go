package auth

import (
	"context"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/redis"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server/interceptors"
	token2 "gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/token"
	"google.golang.org/grpc"
)

var closedMethods = map[string]bool{
	"/SingleSignOn.Auth/Logout":             true,
	"/SingleSignOn.Auth/RefreshAccessToken": true,
	"/SingleSignOn.Auth/ResetPassword":      true,
}

func NewInterceptor(
	cfg *config.Config,
	redisClient *redis.Client,
	tokenSrv *token2.Service,
) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		return Interceptor(ctx, req, info, handler, cfg, tokenSrv, redisClient)
	}
}

func Interceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
	cfg *config.Config,
	tokenService *token2.Service,
	redisClient *redis.Client,
) (interface{}, error) {
	_, exist := closedMethods[info.FullMethod]
	if !exist {
		return handler(ctx, req)
	}

	clientIP := interceptors.GetIP(ctx)
	if clientIP == interceptors.UnknownIP {
		return nil, models.ErrUnauthenticated
	}

	authFailLimiter, err := NewtLimiter(redisClient, cfg)
	if err != nil {
		return nil, err
	}

	token, ok := Extract(ctx)
	if !ok {
		return checkAuthLimitAndReturn(authFailLimiter, ctx, clientIP)
	}

	blocked, err := tokenService.IsBlocked(token)
	if err != nil {
		return nil, err
	}

	if blocked {
		return checkAuthLimitAndReturn(authFailLimiter, ctx, clientIP)
	}

	return handler(ctx, req)
}

func checkAuthLimitAndReturn(
	authFailLimiter interceptors.Limiter,
	ctx context.Context,
	clientIP string,
) (interface{}, error) {
	allow, err := authFailLimiter.Allow(ctx, clientIP)
	if err != nil {
		return nil, err
	}
	if !allow {
		return nil, ErrExceededLimit
	}
	return nil, models.ErrUnauthenticated
}
