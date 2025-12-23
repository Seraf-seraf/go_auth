package token

import (
	"context"
	"crypto/rand"
	"encoding/base64"

	"github.com/golang-jwt/jwt/v5"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	i "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/domain/key"
	tokenTypes "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/domain/token/types"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/domain/token/validator"
	"gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/v1/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Service struct {
	validator        *validator.Validator
	refreshTokenRepo i.RefreshTokenRepository
	keyService       *key.Service
	cfg              *config.Config
}

func NewTokenService(
	refreshTokenRepo i.RefreshTokenRepository,
	keyService *key.Service,
	validator *validator.Validator,
	cfg *config.Config,
) (*Service, error) {
	return &Service{
		validator:        validator,
		refreshTokenRepo: refreshTokenRepo,
		keyService:       keyService,
		cfg:              cfg,
	}, nil
}

type Token interface {
	GetUserID() (uint, error)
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

func (s *Service) ValidateTokenByType(ctx context.Context, token string, typ tokenTypes.Type) (Token, error) {
	switch typ {
	case tokenTypes.AccessToken:
		return s.validator.ValidateAccessToken(ctx, token)
	case tokenTypes.RefreshToken:
		return s.validator.ValidateRefreshToken(ctx, token)
	default:
		return nil, tokenTypes.ErrInvalidTokenType
	}
}

func (s *Service) ValidateClientToken(ctx context.Context, token string) (*models.ClientToken, error) {
	if token == "" {
		return nil, models.ErrMissingClientToken
	}

	clientToken, err := s.validator.ValidateClientToken(ctx, token)
	if err != nil {
		return nil, err
	}

	return clientToken, nil
}

func (s *Service) DeleteUserTokens(ctx context.Context, user *models.User) error {
	if user == nil {
		return status.Error(codes.InvalidArgument, "user is nil")
	}

	return s.refreshTokenRepo.DeleteUserTokens(ctx, user)
}

var ErrTokenServiceIsNil = status.Error(codes.Internal, "tokenService is nil")
