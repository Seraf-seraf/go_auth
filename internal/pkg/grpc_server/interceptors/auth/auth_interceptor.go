package auth

import (
	"context"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/redis"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server/interceptors"
	token2 "gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/token"
	"gitlab.event-horizon.systems/serafim/sso_grpc_definitions/gen/auth"
	"google.golang.org/grpc"
)

var closedMethods = map[string]bool{
	auth.Auth_Logout_FullMethodName:                     true,
	auth.Auth_RefreshTokens_FullMethodName:              true,
	auth.Auth_ResetPassword_FullMethodName:              true,
	auth.Auth_GenerateResetPasswordToken_FullMethodName: true,
}

func NewInterceptor(
	cfg *config.Config,
	redisClient *redis.Client,
	tokenService *token2.Service,
) (grpc.UnaryServerInterceptor, error) {
	if redisClient == nil {
		return nil, redis.ErrRedisClientIsNil
	}

	if tokenService == nil {
		return nil, token2.ErrTokenServiceIsNil
	}

	if cfg == nil {
		return nil, config.ErrConfigIsNil
	}

	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		return Interceptor(ctx, req, info, handler, cfg, tokenService, redisClient)
	}, nil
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
	clientIP := interceptors.GetIP(ctx)
	if clientIP == interceptors.UnknownIP {
		return nil, models.ErrUnauthenticated
	}

	if info.FullMethod == auth.Auth_Register_FullMethodName || info.FullMethod == auth.Auth_Login_FullMethodName {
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
	}

	_, exist := closedMethods[info.FullMethod]
	if !exist {
		return handler(ctx, req)
	}

	token, ok := Extract(ctx)
	if !ok {
		return nil, models.ErrUnauthenticated
	}

	blocked, err := tokenService.IsBlocked(token)
	if err != nil {
		return nil, err
	}

	if blocked {
		return nil, models.ErrUnauthenticated
	}

	ctx = context.WithValue(ctx, "token", token)
	return handler(ctx, req)
}
