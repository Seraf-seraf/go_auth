package auth

import (
	"context"
	"fmt"
	"github.com/go-redis/redis_rate/v10"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/errors"
	redis2 "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/redis"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token"
	"google.golang.org/grpc/codes"
	"net/http"
)

func NewAuthMiddleware(
	cfg *config.Config,
	redisClient *redis2.Client,
	tokenService *token.Service,
) (runtime.Middleware, error) {
	if redisClient == nil {
		return nil, redis2.ErrRedisClientIsNil
	}
	if tokenService == nil {
		return nil, token.ErrTokenServiceIsNil
	}
	if cfg == nil {
		return nil, config.ErrConfigIsNil
	}

	protectedUrl := map[string]bool{
		"/api/v1/logout":         true,
		"/api/v1/refresh_tokens": true,
		"/api/v1/reset_password": true,
	}

	return func(next runtime.HandlerFunc) runtime.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request, pathParams map[string]string) {
			ctx := context.Background()

			if isAuthRoute(r.URL.Path) {
				clientIP := r.RemoteAddr
				if clientIP == "" {
					errors.ErrorJsonWrapper(w, "Permission denied", codes.PermissionDenied)
					return
				}

				key := fmt.Sprintf("throttle:auth:%s", clientIP)

				limiter := redis_rate.NewLimiter(redisClient.Redis)
				limit := redis_rate.PerHour(cfg.Auth.MaxAttempts)

				res, err := limiter.Allow(ctx, key, limit)
				if err != nil {
					errors.ErrorJsonWrapper(w, err.Error(), codes.Internal)
					return
				}
				if res.Allowed == 0 {
					errors.ErrorJsonWrapper(w, "превышено кол-во попыток аутентификации", codes.ResourceExhausted)
					return
				}
			}

			if _, ok := protectedUrl[r.URL.Path]; !ok {
				next(w, r, pathParams)
				return
			}

			extract, ok := Extract(r)
			if !ok {
				errors.ErrorJsonWrapper(w, "Unauthenticated", codes.Unauthenticated)
				return
			}

			blocked, err := tokenService.IsBlocked(ctx, extract)
			if err != nil {
				errors.ErrorJsonWrapper(w, err.Error(), codes.Internal)
				return
			}

			if blocked {
				errors.ErrorJsonWrapper(w, "Permission denied", codes.PermissionDenied)
				return
			}

			ctx = context.WithValue(r.Context(), "token", extract)
			next(w, r.WithContext(ctx), pathParams)
		}
	}, nil
}

func isAuthRoute(uri string) bool {
	authRoutes := map[string]bool{
		"/api/v1/login":    true,
		"/api/v1/register": true,
	}
	return authRoutes[uri]
}
