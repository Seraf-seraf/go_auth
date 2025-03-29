package unit

import (
	"crypto/rand"
	"crypto/rsa"
	"github.com/stretchr/testify/require"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/app"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/repositories/mock"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/token"
	"testing"
)

func NewTestTokenService(t *testing.T) *token.Service {
	mockCfg := &config.Config{}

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
