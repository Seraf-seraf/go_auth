package unit

import (
	"crypto/rand"
	"crypto/rsa"
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/repositories/mock"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/token"
	"testing"
)

func NewTestTokenService(t *testing.T) *token.Service {
	mockCfg := &config.Config{
		App: &config.AppConfig{
			Host: "localhost.test",
		},
	}

	refreshTokenRepo := mock.NewRefreshTokenRepository()
	blackListTokenRepository := mock.NewBlackListTokenRepository()
	resetPasswordToken := mock.ResetPasswordTokenRepository{}

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	assert.NoError(t, err)
	publicKey := &privateKey.PublicKey

	s, err := token.NewTokenService(
		mockCfg,
		refreshTokenRepo,
		resetPasswordToken,
		blackListTokenRepository,
		privateKey,
		publicKey,
	)
	assert.NoError(t, err)

	return s
}
