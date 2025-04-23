package auth

import (
	"net/http"
	"strings"
)

func Extract(r *http.Request) (string, bool) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return "", false
	}

	const prefix = "Bearer "
	if strings.HasPrefix(authHeader, prefix) {
		token := strings.TrimPrefix(authHeader, prefix)
		return token, true
	}

	return "", false
}
