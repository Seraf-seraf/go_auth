package token_test

import (
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/token"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/test_utils/unit"
	"testing"
)

func TestCreateAccessToken(t *testing.T) {
	s := unit.NewTestTokenService(&config.Config{
		App: &config.AppConfig{
			Host: "localhost.test",
		},
	})

	someUser := &models.User{}

	accessToken, err := s.CreateAccessToken(someUser)

	assert.NoError(t, err, "Ошибка создания accessToken")
	assert.IsType(t, &token.AccessToken{}, accessToken, "Неверный тип accessToken")
}
