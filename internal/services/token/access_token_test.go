package token_test

import (
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/unit"
	"testing"
)

func TestCreateAccessToken(t *testing.T) {
	s := unit.NewTestTokenService(t)

	someUser := &models.User{}

	accessToken, err := s.NewAccessToken(someUser)

	assert.NoError(t, err, "Ошибка создания accessToken")
	assert.IsType(t, &jwt.Token{}, accessToken.Jwt)
	assert.IsType(t, "", accessToken.Jwt.Raw)
}
