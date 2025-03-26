package token_test

import (
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/test_utils/unit"
	"testing"
)

func TestAddTokenToBlacklist(t *testing.T) {
	s := unit.NewTestTokenService(&config.Config{
		App: &config.AppConfig{
			Host: "localhost.test",
		},
	})
	someUser := &models.User{}
	token, _ := s.CreateRefreshToken(someUser)

	err := s.AddTokenToBlacklist(token.Token)
	assert.NoError(t, err, "При добавлении токена в черный список возникла ошибка")

	isBlocked, err := s.IsBlocked(token.Token)
	assert.NoError(t, err, "При проверке токена в черном списке возникла ошибка")
	assert.True(t, isBlocked, "Токен не в черном списке!")
}
