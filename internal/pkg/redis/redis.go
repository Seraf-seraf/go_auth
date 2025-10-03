package redis

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"time"
)

type Client struct {
	Redis *redis.Client
}

func NewClient(cfg *config.Config) (*Client, error) {
	addr := fmt.Sprintf("%s:%s", cfg.Redis.Host, cfg.Redis.Port)

	options := &redis.Options{
		Addr:         addr,
		Password:     cfg.Redis.Password,
		DB:           0,
		Protocol:     3,
		DialTimeout:  15 * time.Second,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	r := redis.NewClient(options)

	if _, err := r.Ping(context.Background()).Result(); err != nil {
		return nil, err
	}

	return &Client{
		Redis: r,
	}, nil
}

func (c *Client) Close() error {
	return c.Redis.Close()
}

var ErrRedisClientIsNil = status.Error(codes.Internal, "redis client is nil")
