package throttle

import (
	"context"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/redis"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"time"
)

type Limiter struct {
	client *redis.Client
	cfg    *config.Config
}

func NewLimiter(client *redis.Client, cfg *config.Config) (*Limiter, error) {
	if client == nil {
		return nil, redis.ErrRedisClientIsNil
	}

	return &Limiter{
		client: client,
		cfg:    cfg,
	}, nil
}

func (l *Limiter) Allow(ctx context.Context, key string) error {
	count, err := l.client.Redis.Incr(ctx, key).Result()
	if err != nil {
		return err
	}

	if count == 1 {
		if err = l.client.Redis.Expire(ctx, key, time.Minute).Err(); err != nil {
			return err
		}
	}

	if int(count) > l.cfg.HttpServer.RequestPerMin {
		return status.Error(codes.ResourceExhausted, "превышен лимит запросов в минуту")
	}

	return nil
}
