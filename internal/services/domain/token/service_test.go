package token_test

import (
	"context"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/domain/token"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/unit"
)

func TestNewTokenService(t *testing.T) {
	s := unit.NewTestTokenService(t)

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

	s := unit.NewTestTokenService(t)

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
	s := unit.NewTestTokenService(t)
	someUser := &models.User{}
	accessToken, _ := s.NewAccessToken(someUser)

	parsedToken, err := s.ParseSignedToken(accessToken.Jwt.Raw)
	claims, ok := parsedToken.Claims.(jwt.MapClaims)

	id, err := accessToken.GetUserID()
	assert.NoError(t, err)
	assert.IsType(t, parsedToken, &jwt.Token{})
	assert.Equal(t, someUser.ID, id)
	assert.Equal(t, "accessToken", claims["token_type"])
	assert.NoError(t, err, "Ошибка парсинга токена")
	assert.True(t, parsedToken.Valid, "Невалидный токен")
	assert.True(t, ok)
}
