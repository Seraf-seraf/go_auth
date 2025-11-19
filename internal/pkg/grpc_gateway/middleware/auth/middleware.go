package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-redis/redis_rate/v10"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	pkgerrors "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/errors"
	redis2 "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/redis"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token"
)

type Route struct {
	Method string
	Path   string
}

var ErrUserRepositoryIsNil = errors.New("user repository is nil")

var authRoutes = map[Route]struct{}{
	{http.MethodPost, "/api/v1/login"}:    {},
	{http.MethodPost, "/api/v1/register"}: {},
}

var protectedRoutes = map[Route]struct{}{
	{http.MethodPost, "/api/v1/logout"}:                         {},
	{http.MethodPost, "/api/v1/refresh_tokens"}:                 {},
	{http.MethodPost, "/api/v1/reset_password"}:                 {},
	{http.MethodPatch, "/api/v1/users/{param}"}:                 {},
	{http.MethodPatch, "/api/v1/users/{param}/update_password"}: {},
}

func NewAuthMiddleware(
	cfg *config.Config,
	redisClient *redis2.Client,
	tokenService *token.Service,
	userRepo interfaces.UserRepository,
) (runtime.Middleware, error) {
	const appCtx = "grpc_gateway.middleware.auth.NewAuthMiddleware"
	if redisClient == nil {
		return nil, redis2.ErrRedisClientIsNil
	}
	if tokenService == nil {
		return nil, token.ErrTokenServiceIsNil
	}
	if cfg == nil {
		return nil, config.ErrConfigIsNil
	}
	if userRepo == nil {
		return nil, ErrUserRepositoryIsNil
	}

	return func(next runtime.HandlerFunc) runtime.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request, pathParams map[string]string) {
			ctx := r.Context()
			path := r.URL.Path

			if isAuthRoute(r.Method, path) {
				clientIP := r.RemoteAddr
				if clientIP == "" {
					pkgerrors.ErrorJsonWrapper(w, "Permission denied", codes.PermissionDenied)
					return
				}

				key := fmt.Sprintf("throttle:auth:%s", clientIP)

				limiter := redis_rate.NewLimiter(redisClient.Redis)
				limit := redis_rate.PerHour(cfg.Auth.MaxAttempts)

				res, err := limiter.Allow(ctx, key, limit)
				if err != nil {
					pkgerrors.ErrorJsonWrapper(w, err.Error(), codes.Internal)
					return
				}
				if res.Allowed == 0 {
					pkgerrors.ErrorJsonWrapper(w, "превышено кол-во попыток аутентификации", codes.ResourceExhausted)
					return
				}
			}

			if !isProtectedRoute(r.Method, path) {
				next(w, r.WithContext(ctx), pathParams)
				return
			}

			extractedToken, tokenType, err := Extract(r)
			if err != nil {
				zap.L().Error(appCtx+": extract token failed", zap.Error(err))
				pkgerrors.ErrorJsonWrapper(w, "Unauthenticated", codes.Unauthenticated)
				return
			}

			tokenWithPayload, err := tokenService.ValidateTokenByType(ctx, extractedToken, tokenType)
			if err != nil {
				pkgerrors.ErrorJsonWrapper(w, "Unauthenticated", codes.Unauthenticated)
				return
			}

			userID, err := tokenWithPayload.GetUserID()
			if err != nil {
				pkgerrors.ErrorJsonWrapper(w, "User ID not found", codes.Internal)
				return
			}

			user, err := userRepo.FindById(ctx, userID)
			if err != nil {
				zap.L().Error(appCtx+": find user failed", zap.Error(err))
				pkgerrors.ErrorJsonWrapper(w, "Unauthenticated", codes.Unauthenticated)
				return
			}

			if !user.IsActive {
				pkgerrors.ErrorJsonWrapper(w, models.ErrUserIsNotActivated.Error(), codes.PermissionDenied)
				return
			}

			ctx = context.WithValue(r.Context(), "token", extractedToken)
			ctx = context.WithValue(ctx, "userID", userID)
			next(w, r.WithContext(ctx), pathParams)
		}
	}, nil
}

func isAuthRoute(method, path string) bool {
	_, ok := authRoutes[Route{method, path}]
	return ok
}

func isProtectedRoute(method, path string) bool {
	normalized := normalizePath(path)
	_, ok := protectedRoutes[Route{method, normalized}]
	return ok
}

func normalizePath(path string) string {
	parts := strings.Split(path, "/")
	for i, part := range parts {
		if part == "" {
			continue
		}
		if _, err := strconv.Atoi(part); err == nil {
			parts[i] = "{param}"
			continue
		}
	}
	return strings.Join(parts, "/")
}
