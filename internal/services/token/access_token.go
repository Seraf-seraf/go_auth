package token

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
)

type AccessToken struct {
	Token string
}

func (s *Service) CreateAccessToken(user *models.User) (*AccessToken, error) {
	alg := jwt.SigningMethodRS256

	claims := jwt.MapClaims{
		"iss":        s.cfg.HttpServer.Host,
		"sub":        fmt.Sprintf("%v", user.ID),
		"iat":        time.Now().UTC().Unix(),
		"exp":        time.Now().Add(s.cfg.Token.AccessTTL).UTC().Unix(),
		"kid":        s.keyService.LastKid(),
		"token_type": "access_token",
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
		return nil, err
	}

	return &AccessToken{
		Token: signedToken,
	}, nil
}
