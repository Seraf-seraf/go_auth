package token_test

import (
	"context"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/token"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/test_utils/unit"
	"testing"
)

func TestNewTokenService(t *testing.T) {
	s := unit.NewTestTokenService(nil)

	assert.IsType(t, &token.Service{}, s, "Токен сервис не был создан")
}

func TestExtractTokenFromContext(t *testing.T) {
	tests := []struct {
		name      string
		want      string
		expectErr bool
	}{
		{"Верный токен", "token", false},
		{"Ошибка извлечения токена", "token", true},
	}

	s := unit.NewTestTokenService(nil)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ctx = context.Background()

			if !tt.expectErr {
				ctx = context.WithValue(context.Background(), "token", tt.want)
			}

			v, err := s.ExtractTokenFromContext(ctx)

			if tt.expectErr {
				assert.Error(t, err, "Ожидалась ошибка, но её нет")
			} else {
				assert.NoError(t, err, "Ошибка при извлечении токена из контекста")
				assert.Equal(t, tt.want, v, "Извлечённый токен не совпадает")
			}
		})
	}
}

func TestParseToken(t *testing.T) {
	s := unit.NewTestTokenService(&config.Config{
		App: &config.AppConfig{
			Host: "localhost.test",
		},
	})
	someUser := &models.User{}
	signedToken, _ := s.CreateAccessToken(someUser)

	parsedToken, err := s.ParseSignedToken(signedToken.Token)
	claims, ok := parsedToken.Claims.(jwt.MapClaims)

	assert.IsType(t, parsedToken, &jwt.Token{})
	assert.Equal(t, fmt.Sprint(someUser.ID), claims["sub"])
	assert.Equal(t, "access_token", claims["token_type"])
	assert.NoError(t, err, "Ошибка парсинга токена")
	assert.True(t, parsedToken.Valid, "Невалидный токен")
	assert.True(t, ok)
}
