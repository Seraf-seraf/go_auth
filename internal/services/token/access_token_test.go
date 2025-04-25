package token_test

import (
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/unit"
	"testing"
)

func TestCreateAccessToken(t *testing.T) {
	s := unit.NewTestTokenService(t)

	someUser := &models.User{}

	accessToken, err := s.CreateAccessToken(someUser)

	assert.NoError(t, err, "Ошибка создания accessToken")
	assert.NotEmpty(t, accessToken, "Неверный тип accessToken")
}
