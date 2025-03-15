package token

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"errors"
	"github.com/golang-jwt/jwt/v5"
	_ "github.com/golang-jwt/jwt/v5"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/database"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/logger"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/repositories"
	"os"
	"time"
)

type Service struct {
	refreshTokenRepo       repositories.RefreshTokenRepository
	resetPasswordTokenRepo repositories.ResetPasswordTokenRepository
	privateKey             *rsa.PrivateKey
	publicKey              *rsa.PublicKey
	cfg                    *config.Config
}

const (
	RefreshTokenTtl       = time.Hour * 24 * 30
	AccessTokenTtl        = time.Minute * 15
	ResetPasswordTokenTtl = time.Minute * 10
)

func NewTokenService(cfg *config.Config) (*Service, error) {
	log := logger.GetLogger(cfg)
	dbClient, err := database.NewDBClient(cfg)

	privateKey, publicKey, err := loadKeys(cfg)
	if err != nil {
		return nil, err
	}

	refreshTokenRepo, err := repositories.NewRefreshTokenRepository(dbClient.DB)
	if err != nil {
		log.Error(err)
		return nil, nil
	}

	resetPasswordTokenRepo, err := repositories.NewResetPasswordTokenRepository(dbClient.DB)
	if err != nil {
		log.Error(err)
		return nil, nil
	}

	return &Service{
		refreshTokenRepo:       refreshTokenRepo,
		resetPasswordTokenRepo: resetPasswordTokenRepo,
		privateKey:             privateKey,
		publicKey:              publicKey,
		cfg:                    cfg,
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

	signedToken, err := s.generateSecureToken(32)
	if err != nil {
		return nil, err
	}

	token := &models.RefreshToken{
		UserID:     user.ID,
		Token:      signedToken,
		ExpiresAt:  expiredAt,
		CreatedAt:  &createdAt,
		LastUsedAt: nil,
		User:       user,
	}

	token, err = s.refreshTokenRepo.CreateRefreshToken(token)
	if err != nil {
		return nil, err
	}

	return token, nil
}

func (s *Service) CreateResetPasswordToken(user *models.User) (*models.ResetPasswordToken, error) {
	createdAt := time.Now()
	expiredAt := time.Now().Add(ResetPasswordTokenTtl)

	signedToken, err := s.generateSecureToken(32)
	if err != nil {
		return nil, err
	}

	token := &models.ResetPasswordToken{
		UserID:    user.ID,
		Token:     signedToken,
		ExpiresAt: expiredAt,
		CreatedAt: &createdAt,
		User:      user,
	}

	token, err = s.resetPasswordTokenRepo.CreateResetPasswordToken(token)
	if err != nil {
		return nil, err
	}

	return token, nil
}

func (s *Service) createSignedToken(
	method jwt.SigningMethod,
	claims jwt.Claims,
	opts ...jwt.TokenOption) (string, error) {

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
			return nil, errors.New("неверный метод подписи")
		}

		return s.publicKey, nil
	})

	if err != nil {
		return nil, err
	}

	return token, nil
}

func (s *Service) generateSecureToken(length int) (string, error) {
	bytes := make([]byte, length)

	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	return base64.URLEncoding.EncodeToString(bytes), nil
}
