package rate_limiter

import (
	"context"
	"fmt"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/redis"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
	"net"
	"time"
)

const (
	ReqPerMinute = 200
)

type Limiter interface {
	Allow(ctx context.Context, key string)
}

func NewRateLimitInterceptor(rdb *redis.Client) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		ctx = context.WithValue(ctx, "redisClient", rdb)
		return RateLimitInterceptor(ctx, req, info, handler)
	}
}

func RateLimitInterceptor(
	ctx context.Context,
	req interface{},
	_ *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (interface{}, error) {
	rdb := ctx.Value("redisClient").(*redis.Client)

	clientIP := getIP(ctx)
	key := fmt.Sprintf("rate_limiter:%s", clientIP)

	count, err := rdb.RDB.Incr(ctx, key).Result()
	if err != nil {
		return nil, status.Error(codes.Internal, "ошибка redis в rate limit interceptor")
	}

	if count == 1 {
		rdb.RDB.Expire(ctx, key, time.Minute)
	}

	if count > ReqPerMinute {
		return nil, status.Errorf(codes.ResourceExhausted, "достигнут лимит запросов для IP: %s", clientIP)
	}

	return handler(ctx, req)
}

func getIP(ctx context.Context) string {
	p, ok := peer.FromContext(ctx)
	if !ok {
		return "unknown"
	}

	addr, _, err := net.SplitHostPort(p.Addr.String())
	if err != nil {
		return p.Addr.String()
	}

	return addr
}
