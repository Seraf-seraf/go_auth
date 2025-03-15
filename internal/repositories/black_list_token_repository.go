package repositories

import (
	"context"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/redis"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"time"
)

type BlackListTokenRepository interface {
	AddToken(token string) error
	IsBlocked(token string) (bool, error)
}

const (
	blacklistedTokenKey = "blacklisted_tokens"
	blackListTokenTTl   = time.Hour * 24
)

type blackListTokenRepository struct {
	redisClient *redis.Client
}

func NewBlackListTokenRepository(redis *redis.Client) (BlackListTokenRepository, error) {
	if redis == nil {
		return nil, status.Error(codes.Unimplemented, "не инициализирован клиент redis")
	}

	return &blackListTokenRepository{
		redisClient: redis,
	}, nil
}

func (r *blackListTokenRepository) AddToken(token string) error {
	ctx := context.Background()

	result := r.redisClient.RDB.SAdd(ctx, blacklistedTokenKey, token)
	if result.Err() != nil {
		return result.Err()
	}

	expireResult := r.redisClient.RDB.Expire(ctx, blacklistedTokenKey, blackListTokenTTl)
	if expireResult.Err() != nil {
		return expireResult.Err()
	}

	return nil
}

func (r *blackListTokenRepository) IsBlocked(token string) (bool, error) {
	ctx := context.Background()

	result := r.redisClient.RDB.SIsMember(ctx, blacklistedTokenKey, token)
	if result.Err() != nil {
		return false, result.Err()
	}

	return result.Val(), nil
}
