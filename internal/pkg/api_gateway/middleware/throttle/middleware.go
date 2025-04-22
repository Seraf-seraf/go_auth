package throttle

import (
	"context"
	"fmt"
	"github.com/go-redis/redis_rate/v10"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/errors"
	"google.golang.org/grpc/codes"
	"net/http"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/redis"
)

func NewThrottleMiddleware(
	cfg *config.Config,
	redisClient *redis.Client,
) (runtime.Middleware, error) {
	if redisClient == nil {
		return nil, redis.ErrRedisClientIsNil
	}

	if cfg == nil {
		return nil, config.ErrConfigIsNil
	}

	return func(next runtime.HandlerFunc) runtime.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request, pathParams map[string]string) {
			clientIP := r.RemoteAddr
			key := fmt.Sprintf("throttle:%s", clientIP)

			limiter := redis_rate.NewLimiter(redisClient.Redis)
			limit := redis_rate.PerMinute(cfg.HttpServer.RequestPerMin)

			res, err := limiter.Allow(context.Background(), key, limit)
			if err != nil {
				errors.ErrorJsonWrapper(w, err.Error(), codes.Internal)
			}
			if res.Allowed == 0 {
				errors.ErrorJsonWrapper(w, "превышено кол-во запросов в минуту", codes.ResourceExhausted)
				return
			}

			next(w, r, pathParams)
		}
	}, nil
}
