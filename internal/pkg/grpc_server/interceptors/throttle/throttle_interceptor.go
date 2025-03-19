package throttle

import (
	"context"
	"fmt"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/redis"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server/interceptors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func NewInterceptor(rdb *redis.Client, cfg *config.Config) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		ctx = context.WithValue(ctx, redis.ContextKey, rdb)
		ctx = context.WithValue(ctx, config.ContextKey, cfg)
		return Interceptor(ctx, req, info, handler)
	}
}

func Interceptor(
	ctx context.Context,
	req interface{},
	_ *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (interface{}, error) {
	clientIP := interceptors.GetIP(ctx)
	key := fmt.Sprintf("throttle:%s", clientIP)

	redisClient, ok := ctx.Value(redis.ContextKey).(*redis.Client)
	if !ok {
		return nil, redis.ErrRedisClientIsNil
	}

	cfg, ok := ctx.Value(config.ContextKey).(*config.Config)
	if !ok {
		return nil, config.ErrConfigIsNil
	}

	reqLimiter, err := NewLimiter(redisClient, cfg)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	allow, err := reqLimiter.Allow(ctx, key)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	if !allow {
		return nil, status.Errorf(codes.ResourceExhausted, "достигнут лимит запросов в минуту для IP: %s", clientIP)
	}

	return handler(ctx, req)
}
