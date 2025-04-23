package token_test

import (
	"context"
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/unit"
	"testing"
)

func TestCreateResetPasswordToken(t *testing.T) {
	tokenService := unit.NewTestTokenService(t)
	ctx := context.Background()
	someUser := &models.User{}

	refreshToken, err := tokenService.CreateResetPasswordToken(ctx, someUser)
	assert.NoError(t, err)
	assert.IsType(t, &models.ResetPasswordToken{}, refreshToken)
	assert.NotEmpty(t, refreshToken.Token)
}
