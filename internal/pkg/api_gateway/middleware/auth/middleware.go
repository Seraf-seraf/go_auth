package auth

import (
	"context"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/errors"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/redis"
	token2 "gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/token"
	"google.golang.org/grpc/codes"
	"net/http"
)

func NewAuthMiddleware(
	cfg *config.Config,
	redisClient *redis.Client,
	tokenService *token2.Service,
) (func(http.Handler) http.Handler, error) {
	if redisClient == nil {
		return nil, redis.ErrRedisClientIsNil
	}

	if tokenService == nil {
		return nil, token2.ErrTokenServiceIsNil
	}

	if cfg == nil {
		return nil, config.ErrConfigIsNil
	}

	protectedUrl := map[string]bool{
		"/api/v1/logout":         true,
		"/api/v1/refresh_tokens": true,
		"/api/v1/reset_password": true,
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if isAuthRoute(r.URL.Path) {
				clientIP := r.RemoteAddr
				if clientIP == "" {
					errors.ErrorJsonWrapper(w, models.ErrUnauthenticated.Error(), codes.Unauthenticated)
					return
				}

				authFailLimiter, err := NewtLimiter(redisClient, cfg)
				if err != nil {
					errors.ErrorJsonWrapper(w, err.Error(), codes.Internal)
					return
				}

				err = authFailLimiter.Allow(r.Context(), clientIP)
				if err != nil {
					errors.ErrorJsonWrapper(w, err.Error(), codes.ResourceExhausted)
					return
				}

				next.ServeHTTP(w, r)
				return
			}

			if _, ok := protectedUrl[r.URL.Path]; !ok {
				next.ServeHTTP(w, r)
				return
			}

			token, ok := Extract(r)
			if !ok {
				errors.ErrorJsonWrapper(w, models.ErrUnauthenticated.Error(), codes.Unauthenticated)
				return
			}

			blocked, err := tokenService.IsBlocked(token)
			if err != nil {
				errors.ErrorJsonWrapper(w, err.Error(), codes.Internal)
				return
			}

			if blocked {
				errors.ErrorJsonWrapper(w, models.ErrUnauthenticated.Error(), codes.Unauthenticated)
				return
			}

			ctx := context.WithValue(r.Context(), "token", token)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}, nil
}

func isAuthRoute(uri string) bool {
	authRoutes := map[string]bool{
		"/api/v1/login":    true,
		"/api/v1/register": true,
	}

	return authRoutes[uri]
}
