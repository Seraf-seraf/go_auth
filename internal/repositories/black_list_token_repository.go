package repositories

import (
	"context"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/redis"
	"time"
)

type BlackListTokenRepository interface {
	AddToken(string) error
	IsBlocked(string) (bool, error)
}

const (
	blacklistedTokenKey = "blacklisted_tokens"
	blackListTokenTTl   = time.Hour * 24
)

type blackListTokenRepository struct {
	client *redis.Client
}

func NewBlackListTokenRepository(redisClient *redis.Client) (BlackListTokenRepository, error) {
	if redisClient == nil {
		return nil, redis.ErrRedisClientIsNil
	}

	return &blackListTokenRepository{
		client: redisClient,
	}, nil
}

func (r *blackListTokenRepository) AddToken(token string) error {
	ctx := context.Background()

	result := r.client.Redis.SAdd(ctx, blacklistedTokenKey, token)
	if result.Err() != nil {
		return result.Err()
	}

	expireResult := r.client.Redis.Expire(ctx, blacklistedTokenKey, blackListTokenTTl)
	if expireResult.Err() != nil {
		return expireResult.Err()
	}

	return nil
}

func (r *blackListTokenRepository) IsBlocked(token string) (bool, error) {
	ctx := context.Background()

	result := r.client.Redis.SIsMember(ctx, blacklistedTokenKey, token)
	if result.Err() != nil {
		return false, result.Err()
	}

	return result.Val(), nil
}
