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

func NewInterceptor(cfg *config.Config, redisClient *redis.Client) (grpc.UnaryServerInterceptor, error) {
	if redisClient == nil {
		return nil, redis.ErrRedisClientIsNil
	}

	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {

		return Interceptor(ctx, req, info, handler, cfg, redisClient)
	}, nil
}

func Interceptor(
	ctx context.Context,
	req interface{},
	_ *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
	cfg *config.Config,
	redisClient *redis.Client,
) (interface{}, error) {
	clientIP := interceptors.GetIP(ctx)
	key := fmt.Sprintf("throttle:%s", clientIP)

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
