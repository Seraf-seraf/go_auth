package utils

import (
	"context"
	"strings"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"google.golang.org/grpc/metadata"
)

// ExtractBearerToken извлекает токен из grpc metadata Authorization.
func ExtractBearerToken(ctx context.Context) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", models.ErrMissingClientToken
	}

	values := md.Get("authorization")
	if len(values) == 0 {
		return "", models.ErrMissingClientToken
	}

	value := strings.TrimSpace(values[0])
	if value == "" {
		return "", models.ErrMissingClientToken
	}

	if len(value) > 7 && strings.EqualFold(value[:6], "bearer") {
		token := strings.TrimSpace(value[6:])
		if token == "" {
			return "", models.ErrMissingClientToken
		}
		return token, nil
	}

	return "", models.ErrMissingClientToken
}
