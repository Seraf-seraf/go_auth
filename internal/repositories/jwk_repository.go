package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	redis2 "github.com/redis/go-redis/v9"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/token"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/redis"
	"gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/auth"
	"log"
	"time"
)

type jwkRepository struct {
	client *redis.Client
	jwkTTL time.Duration
}

var (
	jwkListKey = "jwk_list"
)

func NewJwkRepository(cfg *token.Config, redisClient *redis.Client) (interfaces.JwkRepository, error) {
	if redisClient == nil {
		return nil, redis.ErrRedisClientIsNil
	}

	return &jwkRepository{
		client: redisClient,
		jwkTTL: cfg.JwkTTL,
	}, nil
}

func (r *jwkRepository) SaveJwk(ctx context.Context, jwk *auth.JWK) error {
	key := fmt.Sprintf("%s:%s", jwkListKey, jwk.Kid)

	data, err := json.Marshal(jwk)
	if err != nil {
		return err
	}

	err = r.client.Redis.Set(ctx, key, data, r.jwkTTL).Err()
	if err != nil {
		return err
	}

	return nil
}

func (r *jwkRepository) GetJwkSet(ctx context.Context) ([]*auth.JWK, error) {
	keys, err := r.client.Redis.Keys(ctx, "jwk_list:*").Result()
	if err != nil {
		return nil, err
	}

	var jwkSet []*auth.JWK
	for _, key := range keys {
		jwkBytes, err := r.client.Redis.Get(ctx, key).Bytes()
		if errors.Is(err, redis2.Nil) {
			log.Printf("Ключ %v отсутствует в Redis", key)
			continue
		}
		if err != nil {
			return nil, err
		}

		var jwk auth.JWK
		if err = json.Unmarshal(jwkBytes, &jwk); err != nil {
			continue
		}

		jwkSet = append(jwkSet, &jwk)
	}

	return jwkSet, nil
}
