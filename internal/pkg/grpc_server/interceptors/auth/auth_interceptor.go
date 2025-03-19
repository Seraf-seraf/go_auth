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
	tokenSrv *token2.Service,
	redisClient *redis.Client,
	cfg *config.Config,
) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		ctx = context.WithValue(ctx, token2.ContextKey, tokenSrv)
		ctx = context.WithValue(ctx, config.ContextKey, cfg)
		ctx = context.WithValue(ctx, redis.ContextKey, redisClient)
		return Interceptor(ctx, req, info, handler)
	}
}

func Interceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (interface{}, error) {
	clientIP := interceptors.GetIP(ctx)
	if clientIP == interceptors.UnknownIP {
		return nil, models.ErrUnauthenticated
	}

	redisClient, ok := ctx.Value(redis.ContextKey).(*redis.Client)
	if !ok {
		return nil, redis.ErrRedisClientIsNil
	}

	cfg, ok := ctx.Value(config.ContextKey).(*config.Config)
	if !ok {
		return nil, config.ErrConfigIsNil
	}

	authFailLimiter, err := NewtLimiter(redisClient, cfg)
	if err != nil {
		return nil, err
	}

	allow, err := authFailLimiter.Allow(ctx, clientIP)
	if err != nil {
		return nil, err
	}

	if !allow {
		return nil, ErrExceededLimit
	}

	_, exist := closedMethods[info.FullMethod]
	if !exist {
		return handler(ctx, req)
	}

	token, ok := Extract(ctx)
	if !ok {
		return nil, models.ErrUnauthenticated
	}

	tokenService, ok := ctx.Value(token2.ContextKey).(*token2.Service)
	if !ok {
		return nil, token2.ErrTokenServiceIsNil
	}

	blocked, err := tokenService.IsBlocked(token)
	if err != nil {
		return nil, err
	}

	if blocked {
		return nil, models.ErrUnauthenticated
	}

	return handler(ctx, req)
}
