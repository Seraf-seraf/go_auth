package token

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/repositories"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"os"
)

type Service struct {
	refreshTokenRepo         repositories.RefreshTokenRepository
	resetPasswordTokenRepo   repositories.ResetPasswordTokenRepository
	blackListTokenRepository repositories.BlackListTokenRepository
	privateKey               *rsa.PrivateKey
	publicKey                *rsa.PublicKey
	cfg                      *config.Config
}

func NewTokenService(
	cfg *config.Config,
	refreshTokenRepo repositories.RefreshTokenRepository,
	resetPasswordTokenRepo repositories.ResetPasswordTokenRepository,
	blackListTokenRepository repositories.BlackListTokenRepository,
) (*Service, error) {
	privateKey, publicKey, err := parseKeys(cfg)
	if err != nil {
		return nil, err
	}

	return &Service{
		blackListTokenRepository: blackListTokenRepository,
		refreshTokenRepo:         refreshTokenRepo,
		resetPasswordTokenRepo:   resetPasswordTokenRepo,
		privateKey:               privateKey,
		publicKey:                publicKey,
		cfg:                      cfg,
	}, nil
}

func parseKeys(cfg *config.Config) (*rsa.PrivateKey, *rsa.PublicKey, error) {
	privateKeyData, err := os.ReadFile(cfg.Keys.JWTPrivateKeyPath)
	if err != nil {
		return nil, nil, fmt.Errorf("невозможно прочитать приватный ключ: %w", err)
	}

	privateKey, err := jwt.ParseRSAPrivateKeyFromPEM(privateKeyData)
	if err != nil {
		return nil, nil, fmt.Errorf("невозможно спарсить приватный ключ: %w", err)
	}

	publicKeyData, err := os.ReadFile(cfg.Keys.JWTPublicKeyPath)
	if err != nil {
		return nil, nil, fmt.Errorf("невозможно прочитать публичный ключ: %w", err)
	}

	publicKey, err := jwt.ParseRSAPublicKeyFromPEM(publicKeyData)
	if err != nil {
		return nil, nil, fmt.Errorf("невозможно спарсить публичный ключ: %w", err)
	}

	return privateKey, publicKey, nil
}

func (s *Service) createSignedToken(
	method jwt.SigningMethod,
	claims jwt.Claims,
	opts ...jwt.TokenOption,
) (string, error) {

	token := jwt.NewWithClaims(method, claims, opts...)
	signedToken, err := token.SignedString(s.privateKey)
	if err != nil {
		return "", err
	}

	return signedToken, nil
}

func (s *Service) ParseToken(signedToken string) (*jwt.Token, error) {
	token, err := jwt.Parse(signedToken, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, status.Error(codes.FailedPrecondition, "неверный метод подписи")
		}

		return s.publicKey, nil
	})

	if err != nil {
		return nil, err
	}

	return token, nil
}

func (s *Service) createSecureStringToken(length int) (string, error) {
	bytes := make([]byte, length)

	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	return base64.URLEncoding.EncodeToString(bytes), nil
}

func (s *Service) ExtractTokenFromContext(ctx context.Context) (string, error) {
	t, ok := ctx.Value("token").(string)
	if !ok {
		return "", status.Error(codes.NotFound, "token not found")
	}
	return t, nil
}

var ErrTokenServiceIsNil = status.Error(codes.Internal, "tokenService is nil")
