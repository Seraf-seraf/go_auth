package unit

import (
	"crypto/rand"
	"crypto/rsa"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/repositories/mock"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/token"
)

func NewTestTokenService() *token.Service {
	mockCfg := &config.Config{
		App: &config.AppConfig{
			Host: "localhost.test",
		},
	}

	refreshTokenRepo := mock.NewRefreshTokenRepository()
	blackListTokenRepository := mock.NewBlackListTokenRepository()
	resetPasswordToken := mock.ResetPasswordTokenRepository{}

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	publicKey := &privateKey.PublicKey

	s, err := token.NewTokenService(
		mockCfg,
		refreshTokenRepo,
		resetPasswordToken,
		blackListTokenRepository,
		privateKey,
		publicKey,
	)
	if err != nil {
		panic(err)
	}

	return s
}
