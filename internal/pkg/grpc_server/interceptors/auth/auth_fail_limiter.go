package auth

import (
	"context"
	"fmt"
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

func NewtLimiter(client *redis.Client, cfg *config.Config) (interceptors.Limiter, error) {
	if client == nil {
		return nil, redis.ErrRedisClientIsNil
	}

	return &Limiter{
		client: client,
		cfg:    cfg,
	}, nil
}

func (l *Limiter) Allow(ctx context.Context, key string) (bool, error) {
	blockKey := fmt.Sprintf("throttle:block:%s", key)

	blocked, err := l.client.Redis.Get(ctx, blockKey).Result()
	if err == nil && blocked == "1" {
		return false, ErrExceededLimit
	}

	count, err := l.client.Redis.Incr(ctx, key).Result()
	if err != nil {
		return false, status.Error(codes.Internal, err.Error())
	}

	if count == 1 {
		err = l.client.Redis.SetEx(ctx, key, 1, time.Minute).Err()
		if err != nil {
			return false, status.Error(codes.Internal, err.Error())
		}
	}

	if int(count) > l.cfg.Auth.MaxAttempts {
		err = l.client.Redis.SetEx(ctx, blockKey, "1", l.cfg.Auth.LockoutDuration).Err()
		if err != nil {
			return false, err
		}
		return false, ErrExceededLimit
	}

	return true, nil
}

var ErrExceededLimit = status.Error(codes.ResourceExhausted, "превышено кол-во попыток идентификации/регистрации")
