package token_test

import (
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/test_utils/unit"
	"testing"
)

func TestCreateResetPasswordToken(t *testing.T) {
	tokenService := unit.NewTestTokenService(t)

	someUser := &models.User{}

	refreshToken, err := tokenService.CreateResetPasswordToken(someUser)
	assert.NoError(t, err)
	assert.IsType(t, &models.ResetPasswordToken{}, refreshToken)
	assert.NotEmpty(t, refreshToken.Token)
}
