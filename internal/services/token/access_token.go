package token

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
)

const (
	AccessTokenTtl = time.Minute * 15
)

func (s *Service) CreateAccessToken(user *models.User) (string, error) {
	claims := jwt.MapClaims{
		"iss":        s.cfg.App.Host,
		"sub":        fmt.Sprintf("%v", user.ID),
		"iat":        time.Now().Unix(),
		"exp":        time.Now().Add(AccessTokenTtl).Unix(),
		"token_type": "access_token",
	}

	signedToken, err := s.createSignedToken(jwt.SigningMethodRS256, claims)
	if err != nil {
		return "", err
	}

	return signedToken, nil
}
