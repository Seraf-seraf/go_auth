package throttle

import (
	"context"
	"fmt"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/errors"
	"google.golang.org/grpc/codes"
	"net/http"

	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/redis"
)

func NewThrottleMiddleware(
	cfg *config.Config,
	redisClient *redis.Client,
) (func(http.Handler) http.Handler, error) {
	if redisClient == nil {
		return nil, redis.ErrRedisClientIsNil
	}

	if cfg == nil {
		return nil, config.ErrConfigIsNil
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			clientIP := r.RemoteAddr
			key := fmt.Sprintf("throttle:%s", clientIP)

			reqLimiter, err := NewLimiter(redisClient, cfg)
			if err != nil {
				errors.ErrorJsonWrapper(w, err.Error(), codes.Internal)
				return
			}

			err = reqLimiter.Allow(context.Background(), key)
			if err != nil {
				errors.ErrorJsonWrapper(w, err.Error(), codes.Internal)
				return
			}

			next.ServeHTTP(w, r)
		})
	}, nil
}
