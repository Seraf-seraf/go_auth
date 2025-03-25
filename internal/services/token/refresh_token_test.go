package token

import (
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/test_utils"
	"testing"
)

func TestCreateRefreshToken(t *testing.T) {
	s := test_utils.NewTestTokenService()

	someUser := &models.User{}

	token, err := s.CreateRefreshToken(someUser)

	assert.NoError(t, err, "Ошибка при создании refresh_token")
	assert.IsType(t, &models.RefreshToken{}, token, "Не создан refresh_token")
}

func TestDeleteUserTokens(t *testing.T) {
	s := test_utils.NewTestTokenService()

	someUser := &models.User{}

	token, _ := s.CreateRefreshToken(someUser)
	token2, _ := s.CreateRefreshToken(someUser)

	err := s.DeleteUserTokens(someUser)
	assert.NoError(t, err, "Ошибка удаления токена")

	res, err := s.refreshTokenRepo.FindRefreshToken(token.Token)
	assert.NoError(t, err, "Ошибка при поиске токена")
	assert.Nil(t, res, "Токен не был удален")

	res, err = s.refreshTokenRepo.FindRefreshToken(token2.Token)
	assert.NoError(t, err, "Ошибка при поиске токена")
	assert.Nil(t, res, "Токен не был удален")
}

func TestDeleteRefreshToken(t *testing.T) {
	s := test_utils.NewTestTokenService()
	someUser := &models.User{}

	token, _ := s.CreateRefreshToken(someUser)

	err := s.DeleteRefreshToken(token)
	assert.NoError(t, err, "Ошибка при удалении токена")
}

func TestGetValidRefreshToken(t *testing.T) {
	s := test_utils.NewTestTokenService()
	someUser := &models.User{}

	token, _ := s.CreateRefreshToken(someUser)

	token, err := s.GetValidRefreshToken(token.Token)
	assert.NoError(t, err, "Валидный токен не найден")
	assert.IsType(t, &models.RefreshToken{}, token, "Валидный токен не найден")
}

func TestGetValidRefreshToken_whenTokenNotFound(t *testing.T) {
	s := test_utils.NewTestTokenService()
	someUser := &models.User{}

	token, _ := s.CreateRefreshToken(someUser)
	_ = s.DeleteRefreshToken(token)

	token, err := s.GetValidRefreshToken(token.Token)
	assert.Nil(t, err, "Токен не был удален")
	assert.Nil(t, token, "Токен не был удален")
}
