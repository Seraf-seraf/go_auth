package throttle

import (
	"context"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server/interceptors"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/redis"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"time"
)

type Limiter struct {
	client *redis.Client
	cfg    *config.Config
}

func NewLimiter(client *redis.Client, cfg *config.Config) (interceptors.Limiter, error) {
	if client == nil {
		return nil, redis.ErrRedisClientIsNil
	}

	return &Limiter{
		client: client,
		cfg:    cfg,
	}, nil
}

func (l *Limiter) Allow(ctx context.Context, key string) (bool, error) {
	count, err := l.client.Redis.Incr(ctx, key).Result()
	if err != nil {
		return false, status.Error(codes.Internal, err.Error())
	}

	if count == 1 {
		if err = l.client.Redis.SetEx(ctx, key, 1, time.Minute).Err(); err != nil {
			return false, status.Error(codes.Internal, err.Error())
		}
	}

	if int(count) > l.cfg.GrpcServer.ReqPerMinute {
		return false, nil
	}

	return true, nil
}
