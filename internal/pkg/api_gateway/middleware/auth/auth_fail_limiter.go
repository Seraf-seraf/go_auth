package auth

import (
	"context"
	"errors"
	"fmt"
	redis2 "github.com/redis/go-redis/v9"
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

func NewtLimiter(client *redis.Client, cfg *config.Config) (*Limiter, error) {
	if client == nil {
		return nil, redis.ErrRedisClientIsNil
	}

	return &Limiter{
		client: client,
		cfg:    cfg,
	}, nil
}

func (l *Limiter) Allow(ctx context.Context, key string) error {
	blockKey := fmt.Sprintf("throttle:block:%s", key)

	blocked, err := l.client.Redis.Get(ctx, blockKey).Result()
	if err != nil && !errors.Is(err, redis2.Nil) {
		return status.Error(codes.Internal, err.Error())
	}
	if blocked == "1" {
		return ErrExceededLimit
	}

	count, err := l.client.Redis.Incr(ctx, key).Result()
	if err != nil {
		return status.Error(codes.Internal, err.Error())
	}

	ttl := l.client.Redis.TTL(ctx, key).Val()
	if ttl < 0 {
		if err = l.client.Redis.Expire(ctx, key, time.Minute).Err(); err != nil {
			return status.Error(codes.Internal, err.Error())
		}
	}

	if int(count) > l.cfg.Auth.MaxAttempts {
		err = l.client.Redis.Set(ctx, blockKey, "1", l.cfg.Auth.LockoutDuration).Err()
		if err != nil {
			return status.Error(codes.Internal, err.Error())
		}
		return ErrExceededLimit
	}

	return nil
}

var ErrExceededLimit = status.Error(codes.ResourceExhausted, "превышено кол-во попыток идентификации/регистрации")
