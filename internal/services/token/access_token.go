package token

import (
	"fmt"
	tokenTypes "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token/types"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
)

func (s *Service) CreateAccessToken(user *models.User) (string, error) {
	alg := jwt.SigningMethodRS256

	claims := jwt.MapClaims{
		"iss":        s.cfg.HttpServer.Host,
		"sub":        fmt.Sprintf("%v", user.ID),
		"iat":        time.Now().UTC().Unix(),
		"exp":        time.Now().Add(s.cfg.Token.AccessTTL).UTC().Unix(),
		"kid":        s.keyService.LastKid(),
		"token_type": tokenTypes.AccessToken,
	}

	header := jwt.MapClaims{
		"kid": s.keyService.LastKid(),
		"alg": alg.Alg(),
		"typ": "JWT",
	}

	token := jwt.NewWithClaims(alg, claims)
	token.Header = header

	return token.SignedString(s.keyService.PrivateKey())
}
