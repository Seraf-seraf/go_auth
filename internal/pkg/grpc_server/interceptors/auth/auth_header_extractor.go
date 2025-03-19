package auth

import (
	"context"
	"google.golang.org/grpc/metadata"
	"strings"
)

func Extract(ctx context.Context) (string, bool) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", false
	}

	authHeaders, exist := md["authorization"]
	if !exist || len(authHeaders) == 0 {
		return "", false
	}

	token := authHeaders[0]

	const prefix = "Bearer "
	if strings.HasPrefix(token, prefix) {
		token = strings.TrimPrefix(token, prefix)
	} else {
		return "", false
	}

	return token, true
}
