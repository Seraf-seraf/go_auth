package validator

import (
	"context"
	"github.com/golang-jwt/jwt/v5"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/key"
	tokenTypes "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"time"
)

type Validator struct {
	refreshTokenRepo       interfaces.RefreshTokenRepository
	resetPasswordTokenRepo interfaces.ResetPasswordTokenRepository
	keyService             *key.Service
}

func NewValidator(
	refreshTokenRepo interfaces.RefreshTokenRepository,
	resetPasswordTokenRepo interfaces.ResetPasswordTokenRepository,
	keyService *key.Service,
) (*Validator, error) {
	return &Validator{
		refreshTokenRepo:       refreshTokenRepo,
		resetPasswordTokenRepo: resetPasswordTokenRepo,
		keyService:             keyService,
	}, nil
}

func (v *Validator) ValidateRefreshToken(
	ctx context.Context,
	token string,
) (*models.RefreshToken, error) {
	refreshToken, err := v.refreshTokenRepo.FindRefreshToken(ctx, token)
	if err != nil {
		return nil, err
	}

	if refreshToken.ExpiresAt.Before(time.Now()) {
		return nil, models.ErrRefreshTokenExpired
	}

	return refreshToken, nil
}

func (v *Validator) ValidateResetPasswordToken(
	ctx context.Context,
	token string,
) (*models.ResetPasswordToken, error) {
	resetPasswordToken, err := v.resetPasswordTokenRepo.FindResetPasswordToken(ctx, token)
	if err != nil {
		return nil, err
	}

	if resetPasswordToken.ExpiresAt.Before(time.Now()) {
		return nil, models.ErrResetPasswordTokenExpired
	}

	return resetPasswordToken, nil
}

func (v *Validator) ValidateAccessToken(ctx context.Context, tokenStr string) (*models.AccessToken, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, status.Errorf(codes.Unauthenticated, "unexpected signing method: %v", token.Header["alg"])
		}

		kid, ok := token.Header["kid"].(string)
		if !ok || kid == "" {
			return nil, status.Error(codes.Unauthenticated, "missing kid in token header")
		}

		pubKey, err := v.keyService.GetPublicKeyByKid(ctx, kid)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to get public key: %v", err)
		}

		return pubKey, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}))

	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "token parse error: %v", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, status.Error(codes.Unauthenticated, "invalid JWT token")
	}

	tokenTypeStr, ok := claims["token_type"].(string)
	if !ok || tokenTypes.Type(tokenTypeStr) != tokenTypes.AccessToken {
		return nil, status.Errorf(codes.Unauthenticated, "unexpected token_type: %v", claims["token_type"])
	}

	return &models.AccessToken{
		Jwt: token,
	}, nil
}
