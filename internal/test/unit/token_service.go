package unit

import (
	"github.com/stretchr/testify/require"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/http_server"
	token2 "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/token"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token"
	mock "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/mocks"
	"testing"
	"time"
)

func NewTestTokenService(t *testing.T) *token.Service {
	mockCfg := &config.Config{
		HttpServer: &http_server.Config{
			Host: "localhost_test",
		},
		Token: &token2.Config{
			AccessTTL:             15 * time.Minute,
			RefreshTTL:            15 * time.Minute,
			RefreshTokenLimit:     3,
			JwkTTL:                15 * time.Minute,
			ResetPasswordTokenTTL: 15 * time.Minute,
		},
	}

	refreshTokenRepo := mock.NewRefreshTokenRepository()
	resetPasswordTokenRepo := mock.NewResetPasswordTokenRepository()
	jwkRepo := mock.NewJwkRepository()

	s, err := token.NewTokenService(
		mockCfg,
		refreshTokenRepo,
		resetPasswordTokenRepo,
		jwkRepo,
	)
	require.NoError(t, err)

	return s
}
