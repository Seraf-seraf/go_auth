package validator

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/domain/key"
	tokenTypes "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/domain/token/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Validator struct {
	refreshTokenRepo interfaces.RefreshTokenRepository
	keyService       *key.Service
}

func NewValidator(
	refreshTokenRepo interfaces.RefreshTokenRepository,
	keyService *key.Service,
) (*Validator, error) {
	return &Validator{
		refreshTokenRepo: refreshTokenRepo,
		keyService:       keyService,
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

func (v *Validator) ValidateAccessToken(ctx context.Context, tokenStr string) (*models.AccessToken, error) {
	token, claims, err := v.parseAndValidateJWT(ctx, tokenStr)
	if err != nil {
		return nil, err
	}

	tokenTypeStr, ok := claims["token_type"].(string)
	if !ok || tokenTypes.Type(tokenTypeStr) != tokenTypes.AccessToken {
		return nil, status.Errorf(codes.Unauthenticated, "unexpected token_type: %v", claims["token_type"])
	}

	return &models.AccessToken{
		Jwt: token,
	}, nil
}

func (v *Validator) ValidateClientToken(ctx context.Context, tokenStr string) (*models.ClientToken, error) {
	_, claims, err := v.parseAndValidateJWT(ctx, tokenStr)
	if err != nil {
		return nil, err
	}

	tokenTypeStr, ok := claims["token_type"].(string)
	if !ok || tokenTypes.Type(tokenTypeStr) != tokenTypes.ClientAccessToken {
		return nil, models.ErrInvalidClientToken
	}

	subject, ok := claims["sub"].(string)
	if !ok || subject == "" {
		return nil, models.ErrInvalidClientToken
	}

	scopes, err := extractScopes(claims["scopes"])
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid scopes: %v", err)
	}

	expiresAt, err := extractExpiry(claims["exp"])
	if err != nil {
		return nil, err
	}

	return &models.ClientToken{
		ClientID:  subject,
		Scopes:    scopes,
		ExpiresAt: expiresAt,
		Raw:       tokenStr,
	}, nil
}

func (v *Validator) parseAndValidateJWT(ctx context.Context, tokenStr string) (*jwt.Token, jwt.MapClaims, error) {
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
		return nil, nil, status.Errorf(codes.Unauthenticated, "token parse error: %v", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, nil, status.Error(codes.Unauthenticated, "invalid JWT token")
	}

	return token, claims, nil
}

func extractScopes(value interface{}) ([]string, error) {
	if value == nil {
		return nil, nil
	}

	switch v := value.(type) {
	case []interface{}:
		result := make([]string, 0, len(v))
		for _, scopeValue := range v {
			text, ok := scopeValue.(string)
			if !ok {
				return nil, fmt.Errorf("unexpected scope type %T", scopeValue)
			}
			result = append(result, text)
		}
		return result, nil
	case []string:
		return v, nil
	case string:
		return []string{v}, nil
	default:
		return nil, fmt.Errorf("unexpected scopes value type %T", value)
	}
}

func extractExpiry(value interface{}) (time.Time, error) {
	switch exp := value.(type) {
	case float64:
		return time.Unix(int64(exp), 0).UTC(), nil
	case json.Number:
		v, err := exp.Int64()
		if err != nil {
			return time.Time{}, err
		}
		return time.Unix(v, 0).UTC(), nil
	default:
		return time.Time{}, fmt.Errorf("unexpected exp type %T", value)
	}
}
