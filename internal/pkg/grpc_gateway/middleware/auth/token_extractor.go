package auth

import (
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/token"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"net/http"
	"strings"
)

// Extract извлекает токен из заголовков Authorization, X-Refresh-Token, X-Reset-Password-Token
func Extract(r *http.Request) (string, token.Type, error) {
	if authHeader := r.Header.Get("Authorization"); authHeader != "" {
		const prefix = "Bearer "
		if strings.HasPrefix(authHeader, prefix) {
			accessToken := strings.TrimPrefix(authHeader, prefix)
			return accessToken, token.AccessToken, nil
		}
	}

	if refreshToken := r.Header.Get("X-Refresh-Token"); refreshToken != "" {
		return refreshToken, token.RefreshToken, nil
	}

	if resetPasswordToken := r.Header.Get("X-Reset-Password-Token"); resetPasswordToken != "" {
		return resetPasswordToken, token.ResetPasswordToken, nil
	}

	return "", "", status.Error(codes.NotFound, "token not found")
}
