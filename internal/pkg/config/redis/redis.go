package redis

import (
	"fmt"
	"github.com/redis/go-redis/v9"
	_ "github.com/redis/go-redis/v9"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/logger"
)

type Client struct {
	RDB *redis.Client
}

func NewClient(cfg *config.Config) (*Client, error) {
	log := logger.GetLogger(cfg)
	addr := fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort)

	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: cfg.RedisPassword,
		DB:       0,
		Protocol: 3,
	})

	log.Println("Успешное подключение к redis")

	return &Client{rdb}, nil
}
