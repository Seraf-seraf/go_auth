package token

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
)

const (
	AccessTokenTtl = time.Minute * 15
)

type AccessToken struct {
	Token string
}

func (s *Service) CreateAccessToken(user *models.User) (*AccessToken, error) {
	claims := jwt.MapClaims{
		"iss":        s.cfg.HttpServer.Host,
		"sub":        fmt.Sprintf("%v", user.ID),
		"iat":        time.Now().UTC().Unix(),
		"exp":        time.Now().Add(AccessTokenTtl).UTC().Unix(),
		"token_type": "access_token",
	}

	signedToken, err := s.createSignedToken(jwt.SigningMethodRS256, claims)
	if err != nil {
		return nil, err
	}

	return &AccessToken{
		Token: signedToken,
	}, nil
}
