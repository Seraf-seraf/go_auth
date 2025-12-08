package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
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
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/domain/token"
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
	{http.MethodPost, "/api/v1/logout"}:                 {},
	{http.MethodPost, "/api/v1/refresh_tokens"}:         {},
	{http.MethodPost, "/api/v1/reset_password"}:         {},
	{http.MethodPatch, "/api/v1/users"}:                 {},
	{http.MethodPatch, "/api/v1/users/update_password"}: {},
}

var protectedRoutePrefixes = []Route{
	{http.MethodGet, "/api/v1/users/"},
}

func New(
	cfg *config.Config,
	redisClient *redis2.Client,
	tokenService *token.Service,
	userRepo interfaces.UserRepository,
) (runtime.Middleware, error) {
	const appCtx = "grpc_gateway.middleware.auth.New"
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
					pkgerrors.ErrorJsonWrapper(w, pkgerrors.NewAuthError(codes.PermissionDenied, "Permission denied"))
					return
				}

				key := fmt.Sprintf("throttle:auth:%s", clientIP)

				limiter := redis_rate.NewLimiter(redisClient.Redis)
				limit := redis_rate.PerHour(cfg.Auth.MaxAttempts)

				res, err := limiter.Allow(ctx, key, limit)
				if err != nil {
					pkgerrors.ErrorJsonWrapper(w, pkgerrors.NewInternalError(err.Error()))
					return
				}
				if res.Allowed == 0 {
					pkgerrors.ErrorJsonWrapper(w, pkgerrors.NewAuthError(codes.ResourceExhausted, "превышено кол-во попыток аутентификации"))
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
				pkgerrors.ErrorJsonWrapper(w, pkgerrors.NewAuthError(codes.Unauthenticated, "Unauthenticated"))
				return
			}

			tokenWithPayload, err := tokenService.ValidateTokenByType(ctx, extractedToken, tokenType)
			if err != nil {
				pkgerrors.ErrorJsonWrapper(w, pkgerrors.NewAuthError(codes.Unauthenticated, "Unauthenticated"))
				return
			}

			userID, err := tokenWithPayload.GetUserID()
			if err != nil {
				pkgerrors.ErrorJsonWrapper(w, pkgerrors.NewInternalError("User ID not found"))
				return
			}

			user, err := userRepo.FindById(ctx, userID)
			if err != nil {
				zap.L().Error(appCtx+": find user failed", zap.Error(err))
				pkgerrors.ErrorJsonWrapper(w, pkgerrors.NewAuthError(codes.Unauthenticated, "Unauthenticated"))
				return
			}

			if !user.IsActive {
				pkgerrors.ErrorJsonWrapper(w, models.ErrUserIsNotActivated)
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
	if _, ok := protectedRoutes[Route{method, path}]; ok {
		return true
	}

	for _, route := range protectedRoutePrefixes {
		if route.Method == method && strings.HasPrefix(path, route.Path) {
			return true
		}
	}

	return false
}
