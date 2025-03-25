package token

import (
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/test_utils"
	"testing"
)

func TestAddTokenToBlacklist(t *testing.T) {
	s := test_utils.NewTestTokenService()
	token, _ := s.createSecureStringToken(100)

	err := s.AddTokenToBlacklist(token)
	assert.NoError(t, err, "При добавлении токена в черный список возникла ошибка")

	isBlocked, err := s.IsBlocked(token)
	assert.NoError(t, err, "При проверке токена в черном списке возникла ошибка")
	assert.True(t, isBlocked, "Токен не в черном списке!")
}
