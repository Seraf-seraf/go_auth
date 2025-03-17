package token

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	_ "github.com/golang-jwt/jwt/v5"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/repositories"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"math/big"
	"os"
	"time"
)

type Service struct {
	refreshTokenRepo         repositories.RefreshTokenRepository
	resetPasswordTokenRepo   repositories.ResetPasswordTokenRepository
	blackListTokenRepository repositories.BlackListTokenRepository
	privateKey               *rsa.PrivateKey
	publicKey                *rsa.PublicKey
	cfg                      *config.Config
}

type JWK struct {
	Kty       string `json:"kty"`
	N         string `json:"n"`
	E         string `json:"e"`
	Alg       string `json:"alg"`
	Kid       string `json:"kid"`
	PublicKey string `json:"public_key"`
}

const (
	RefreshTokenTtl       = time.Hour * 24 * 30
	AccessTokenTtl        = time.Minute * 15
	ResetPasswordTokenTtl = time.Minute * 10
	AppKid                = "ritm_sso_service"
)

var (
	ErrInvalidToken = status.Error(codes.Unauthenticated, "неверный токен")
)

func NewTokenService(
	cfg *config.Config,
	refreshTokenRepo repositories.RefreshTokenRepository,
	resetPasswordTokenRepo repositories.ResetPasswordTokenRepository,
	blackListTokenRepository repositories.BlackListTokenRepository,
) (*Service, error) {
	privateKey, publicKey, err := loadKeys(cfg)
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

func (s *Service) CreateRefreshToken(user *models.User) (*models.RefreshToken, error) {
	createdAt := time.Now()
	expiredAt := time.Now().Add(RefreshTokenTtl)

	signedToken, err := s.generateSecureToken(32)
	if err != nil {
		return nil, err
	}

	token := &models.RefreshToken{
		UserID:    user.ID,
		Token:     signedToken,
		ExpiresAt: expiredAt,
		CreatedAt: &createdAt,
		User:      user,
	}

	token, err = s.refreshTokenRepo.CreateRefreshToken(token)
	if err != nil {
		return nil, err
	}

	err = s.refreshTokenRepo.DeleteOldestUserToken(user)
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

func (s *Service) DeleteUserTokens(user *models.User) error {
	err := s.refreshTokenRepo.DeleteUserTokens(user)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) DeleteRefreshToken(token *models.RefreshToken) error {
	err := s.refreshTokenRepo.DeleteRefreshToken(token)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) AddTokenToBlacklist(token *jwt.Token) error {
	err := s.blackListTokenRepository.AddToken(token.Raw)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) IsBlocked(token string) (bool, error) {
	blocked, err := s.blackListTokenRepository.IsBlocked(token)
	if err != nil {
		return true, err
	}

	return blocked, nil
}

func (s *Service) GenerateJWK() (*JWK, error) {
	n := base64.RawURLEncoding.EncodeToString(s.publicKey.N.Bytes())
	e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(s.publicKey.E)).Bytes())

	pubASN1, err := x509.MarshalPKIXPublicKey(s.publicKey)
	if err != nil {
		return nil, err
	}
	pubPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubASN1})

	jwk := &JWK{
		Kty:       "RSA",
		N:         n,
		E:         e,
		Alg:       "RS256",
		Kid:       AppKid,
		PublicKey: string(pubPEM),
	}

	return jwk, nil
}

func (s *Service) GetValidRefreshToken(token string) (*models.RefreshToken, error) {
	refreshToken, err := s.refreshTokenRepo.FindRefreshToken(token)
	if err != nil {
		return nil, err
	}

	if refreshToken == nil {
		return nil, nil
	}

	if refreshToken.ExpiresAt.Before(time.Now()) {
		return nil, nil
	}

	return refreshToken, nil
}
