package token

import (
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
	"testing"
)

func TestCreateAccessToken(t *testing.T) {
	s := SetupTestTokenService()

	someUser := &models.User{}

	accessToken, err := s.CreateAccessToken(someUser)

	assert.NoError(t, err, "Ошибка создания accessToken")
	assert.IsType(t, &AccessToken{}, accessToken, "Неверный тип accessToken")
}
