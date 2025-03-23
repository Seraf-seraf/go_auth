package redis

import (
	"context"
	"crypto/tls"
	"fmt"
	"github.com/redis/go-redis/v9"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"log"
)

type Client struct {
	RDB *redis.Client
}

func NewTlsClient(cfg *config.Config) (*Client, error) {
	addr := fmt.Sprintf("%s:%s", cfg.Redis.Host, cfg.Redis.TlsPort)

	clientCert, err := tls.LoadX509KeyPair(cfg.Redis.ClientCrtPath, cfg.Redis.ClientPrivateKeyPath)
	if err != nil {
		return nil, err
	}

	insecureSkipVerify := false
	if cfg.App.Env == "local" {
		insecureSkipVerify = true
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: cfg.Redis.Password,
		DB:       0,
		Protocol: 3,
		TLSConfig: &tls.Config{
			Certificates:       append([]tls.Certificate{}, clientCert),
			InsecureSkipVerify: insecureSkipVerify,
		},
	})

	pong, err := rdb.Ping(context.Background()).Result()
	if err != nil {
		log.Fatal(err)
	}

	log.Println(pong)

	return &Client{
		RDB: rdb,
	}, nil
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

var ErrRedisClientIsNil = status.Error(codes.Internal, "redis client is nil")
