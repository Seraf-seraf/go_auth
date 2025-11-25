package token

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	tokenTypes "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/domain/token/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Service) NewClientAccessToken(client *models.SystemClient) (string, time.Duration, error) {
	if client == nil {
		return "", 0, status.Error(codes.InvalidArgument, "system client is nil")
	}

	ttl := s.cfg.Token.ClientAccessTTL
	if ttl <= 0 {
		return "", 0, status.Error(codes.Internal, "client access ttl is not configured")
	}

	now := time.Now().UTC()
	alg := jwt.SigningMethodRS256

	claims := jwt.MapClaims{
		"iss":        s.cfg.HttpServer.Host,
		"sub":        client.ClientID,
		"iat":        now.Unix(),
		"exp":        now.Add(ttl).Unix(),
		"kid":        s.keyService.LastKid(),
		"token_type": tokenTypes.ClientAccessToken,
		"scopes":     []string(client.Scopes),
	}

	header := jwt.MapClaims{
		"kid": s.keyService.LastKid(),
		"alg": alg.Alg(),
		"typ": "JWT",
	}

	token := jwt.NewWithClaims(alg, claims)
	token.Header = header

	signedToken, err := token.SignedString(s.keyService.PrivateKey())
	if err != nil {
		return "", 0, fmt.Errorf("sign client token: %w", err)
	}

	return signedToken, ttl, nil
}
