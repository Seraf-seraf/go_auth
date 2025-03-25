package token

import (
	"context"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/repositories/mock"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/test_utils"
	"testing"
)

func TestNewTokenService(t *testing.T) {
	s := test_utils.NewTestTokenService()

	assert.IsType(t, &Service{}, s, "Токен сервис не был создан")
}

func TestNewTokenService_whenInvalidConfig(t *testing.T) {
	refreshTokenRepo := &mock.RefreshTokenRepository{}
	blackListTokenRepository := &mock.BlackListTokenRepository{}
	resetPasswordToken := &mock.ResetPasswordTokenRepository{}

	mockCfg := &config.Config{
		App: config.AppConfig{
			Host: "localhost_test",
		},
	}

	s, err := NewTokenService(mockCfg, refreshTokenRepo, resetPasswordToken, blackListTokenRepository)

	assert.Nil(t, s, "Токен сервис не должен был создаться")
	assert.Error(t, err, "Не вернулась ошибка, токен сервис не создан")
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

	s := test_utils.NewTestTokenService()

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
	s := test_utils.NewTestTokenService()
	signedToken, _ := s.createSignedToken(jwt.SigningMethodRS256, jwt.MapClaims{
		"some_field": "value",
	})

	parsedToken, err := s.ParseToken(signedToken)
	claims, ok := parsedToken.Claims.(jwt.MapClaims)

	assert.IsType(t, parsedToken, &jwt.Token{})
	assert.Equal(t, "value", claims["some_field"])
	assert.NoError(t, err, "Ошибка парсинга токена")
	assert.True(t, parsedToken.Valid, "Невалидный токен")
	assert.True(t, ok)
}

func Test_createSecureStringToken(t *testing.T) {
	s := test_utils.NewTestTokenService()
	token, err := s.createSecureStringToken(32)

	assert.NoError(t, err, "Ошибка генерации токена")
	assert.NotEmpty(t, token, "Пустой токен")
}

func Test_createSignedToken(t *testing.T) {
	s := test_utils.NewTestTokenService()
	signedToken, err := s.createSignedToken(jwt.SigningMethodRS256, jwt.MapClaims{})

	assert.NoError(t, err, "Ошибка при создании подписанного токена")
	assert.NotEmpty(t, signedToken, "Пустой токен")
}
