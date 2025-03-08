package token

import (
	"crypto/rsa"
	"errors"
	"github.com/golang-jwt/jwt/v5"
	_ "github.com/golang-jwt/jwt/v5"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"os"
	"time"
)

type Service struct {
	PrivateKey *rsa.PrivateKey
	PublicKey  *rsa.PublicKey
	cfg        *config.Config
}

const (
	RefreshTokenTtl       = time.Hour * 24 * 30
	AccessTokenTtl        = time.Minute * 15
	ResetPasswordTokenTtl = time.Minute * 10
)

func NewTokenService(cfg *config.Config) (*Service, error) {
	privateKey, publicKey, err := loadKeys(cfg)
	if err != nil {
		return nil, err
	}

	return &Service{
		PrivateKey: privateKey,
		PublicKey:  publicKey,
		cfg:        cfg,
	}, nil
}

func loadKeys(cfg *config.Config) (*rsa.PrivateKey, *rsa.PublicKey, error) {
	privateKeyData, err := os.ReadFile(cfg.JWTPrivateKeyPath)
	if err != nil {
		return nil, nil, err
	}

	privateKey, err := jwt.ParseRSAPrivateKeyFromPEM(privateKeyData)
	if err != nil {
		return nil, nil, err
	}

	publicKeyData, err := os.ReadFile(cfg.JWTPublicKeyPath)
	if err != nil {
		return nil, nil, err
	}

	publicKey, err := jwt.ParseRSAPublicKeyFromPEM(publicKeyData)
	if err != nil {
		return nil, nil, err
	}

	return privateKey, publicKey, nil
}

func (s *Service) CreateAccessToken(user *models.User) (string, error) {
	claims := jwt.MapClaims{
		"iss":        s.cfg.AppHost,
		"sub":        user.ID,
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

func (s *Service) CreateRefreshToken(user *models.User) (*models.RefreshToken, error) {
	createdAt := time.Now()
	expiredAt := time.Now().Add(RefreshTokenTtl)

	claims := jwt.MapClaims{
		"iss":        s.cfg.AppHost,
		"sub":        user.ID,
		"iat":        createdAt.Unix(),
		"exp":        expiredAt.Unix(),
		"token_type": "refresh_token",
	}

	signedToken, err := s.createSignedToken(jwt.SigningMethodRS256, claims)
	if err != nil {
		return nil, err
	}

	return &models.RefreshToken{
		UserID:     user.ID,
		Token:      signedToken,
		ExpiresAt:  expiredAt,
		CreatedAt:  &createdAt,
		LastUsedAt: nil,
		User:       user,
	}, nil
}

func (s *Service) CreateResetPasswordToken(user *models.User) (*models.ResetPasswordToken, error) {
	createdAt := time.Now()
	expiredAt := time.Now().Add(ResetPasswordTokenTtl)

	claims := jwt.MapClaims{
		"iss":        s.cfg.AppHost,
		"sub":        user.ID,
		"iat":        createdAt.Unix(),
		"exp":        expiredAt.Unix(),
		"token_type": "reset_password",
	}

	signedToken, err := s.createSignedToken(jwt.SigningMethodRS256, claims)
	if err != nil {
		return nil, err
	}

	return &models.ResetPasswordToken{
		UserID:    user.ID,
		Token:     signedToken,
		ExpiresAt: expiredAt,
		CreatedAt: &createdAt,
		User:      user,
	}, nil
}

func (s *Service) createSignedToken(
	method jwt.SigningMethod,
	claims jwt.Claims,
	opts ...jwt.TokenOption) (string, error) {

	token := jwt.NewWithClaims(method, claims, opts...)
	signedToken, err := token.SignedString(s.PrivateKey)
	if err != nil {
		return "", err
	}

	return signedToken, nil
}

func (s *Service) ParseToken(signedToken string) (*jwt.Token, error) {
	token, err := jwt.Parse(signedToken, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, errors.New("неверный метод подписи")
		}

		return s.PublicKey, nil
	})

	if err != nil {
		return nil, err
	}

	return token, nil
}
