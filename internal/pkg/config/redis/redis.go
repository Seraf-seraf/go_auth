package redis

import (
	"fmt"
	"github.com/redis/go-redis/v9"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Client struct {
	RDB *redis.Client
}

func NewClient(cfg *config.Config) (*Client, error) {
	addr := fmt.Sprintf("%s:%s", cfg.Redis.Host, cfg.Redis.Port)

	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: cfg.Redis.Password,
		DB:       0,
		Protocol: 3,
	})

	return &Client{
		RDB: rdb,
	}, nil
}

const ContextKey = "redisClient"

var ErrRedisClientIsNil = status.Error(codes.Internal, "redis client is nil")
