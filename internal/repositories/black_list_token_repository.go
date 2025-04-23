package repositories

import (
	"context"
	i "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/redis"
	"time"
)

const (
	blacklistedTokenKey = "blacklisted_tokens"
	blackListTokenTTl   = time.Hour * 24
)

type blackListTokenRepository struct {
	client *redis.Client
}

func NewBlackListTokenRepository(redisClient *redis.Client) (i.BlackListTokenRepository, error) {
	if redisClient == nil {
		return nil, redis.ErrRedisClientIsNil
	}

	return &blackListTokenRepository{
		client: redisClient,
	}, nil
}

func (r *blackListTokenRepository) AddToken(ctx context.Context, token string) error {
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

func (r *blackListTokenRepository) IsBlocked(ctx context.Context, token string) (bool, error) {
	result := r.client.Redis.SIsMember(ctx, blacklistedTokenKey, token)
	if result.Err() != nil {
		return false, result.Err()
	}

	return result.Val(), nil
}
