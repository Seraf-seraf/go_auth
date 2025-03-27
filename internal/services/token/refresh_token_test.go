package token_test

import (
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/test_utils/unit"
	"testing"
)

func TestCreateRefreshToken(t *testing.T) {
	s := unit.NewTestTokenService(&config.Config{
		App: &config.AppConfig{
			Host: "localhost.test",
		},
	})
	someUser := &models.User{}

	token, err := s.CreateRefreshToken(someUser)

	assert.NoError(t, err, "Ошибка при создании refresh_token")
	assert.IsType(t, &models.RefreshToken{}, token, "Не создан refresh_token")
}

func TestDeleteRefreshToken(t *testing.T) {
	s := unit.NewTestTokenService(nil)
	someUser := &models.User{}

	token, _ := s.CreateRefreshToken(someUser)

	err := s.DeleteRefreshToken(token)
	assert.NoError(t, err, "Ошибка при удалении токена")
}

func TestGetValidRefreshToken(t *testing.T) {
	s := unit.NewTestTokenService(nil)
	someUser := &models.User{}

	token, _ := s.CreateRefreshToken(someUser)

	token, err := s.GetValidRefreshToken(token.Token)
	assert.NoError(t, err, "Валидный токен не найден")
	assert.IsType(t, &models.RefreshToken{}, token, "Валидный токен не найден")
}

func TestGetValidRefreshToken_whenTokenNotFound(t *testing.T) {
	s := unit.NewTestTokenService(nil)
	someUser := &models.User{}

	token, _ := s.CreateRefreshToken(someUser)
	_ = s.DeleteRefreshToken(token)

	token, err := s.GetValidRefreshToken(token.Token)
	assert.ErrorIs(t, models.ErrRefreshTokenNotFound, err)
	assert.Nil(t, token, "Токен не был удален")
}
