package unit

import (
	"crypto/rand"
	"crypto/rsa"
	"github.com/stretchr/testify/require"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/http_server"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token"
	mock "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/mocks"
	"testing"
)

func NewTestTokenService(t *testing.T) *token.Service {
	mockCfg := &config.Config{
		HttpServer: &http_server.Config{
			Host: "localhost_test",
		},
	}

	refreshTokenRepo := mock.NewRefreshTokenRepository()
	blackListTokenRepository := mock.NewBlackListTokenRepository()
	resetPasswordToken := mock.NewResetPasswordTokenRepository()

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	publicKey := &privateKey.PublicKey

	s, err := token.NewTokenService(
		mockCfg,
		refreshTokenRepo,
		resetPasswordToken,
		blackListTokenRepository,
		privateKey,
		publicKey,
	)
	require.NoError(t, err)

	return s
}
