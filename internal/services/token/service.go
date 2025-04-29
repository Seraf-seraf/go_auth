package token

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"github.com/golang-jwt/jwt/v5"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	i "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/key"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token/validator"
	"gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Service struct {
	refreshTokenRepo       i.RefreshTokenRepository
	resetPasswordTokenRepo i.ResetPasswordTokenRepository
	keyService             *key.Service
	validator              *validator.Validator
	cfg                    *config.Config
}

func NewTokenService(
	cfg *config.Config,
	refreshTokenRepo i.RefreshTokenRepository,
	resetPasswordTokenRepo i.ResetPasswordTokenRepository,
	jwkRepo i.JwkRepository,
) (*Service, error) {
	s := &Service{
		refreshTokenRepo:       refreshTokenRepo,
		resetPasswordTokenRepo: resetPasswordTokenRepo,
		cfg:                    cfg,
	}

	keyService, err := key.NewKeyService(jwkRepo)
	if err != nil {
		return nil, err
	}

	s.keyService = keyService
	s.validator = validator.NewValidator(s.refreshTokenRepo)

	return s, nil
}

func (s *Service) GetJwkSet(ctx context.Context) ([]*auth.JWK, error) {
	set, err := s.keyService.GetJwkSet(ctx)
	if err != nil {
		return nil, err
	}
	return set, nil
}

func (s *Service) RotateKeys(ctx context.Context) error {
	return s.keyService.RotateKeys(ctx)
}

func (s *Service) ParseSignedToken(signedToken string) (*jwt.Token, error) {
	token, err := jwt.Parse(signedToken, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, status.Error(codes.FailedPrecondition, "неверный метод подписи")
		}

		return s.keyService.PublicKey(), nil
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
