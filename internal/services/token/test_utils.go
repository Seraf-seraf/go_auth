package token

import (
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/repositories/mock"
	"os"
)

func SetupTestTokenService() *Service {
	if _, err := os.Stat("./testdata/key.test"); os.IsNotExist(err) {
		panic(err)
	}

	if _, err := os.Stat("./testdata/crt.test"); os.IsNotExist(err) {
		panic(err)
	}

	mockCfg := &config.Config{
		App: config.AppConfig{
			Host: "localhost_test",
		},
		Keys: config.KeysConfig{
			JWTPrivateKeyPath: "./testdata/key.test",
			JWTPublicKeyPath:  "./testdata/crt.test",
		},
	}

	refreshTokenRepo := &mock.RefreshTokenRepository{}
	blackListTokenRepository := &mock.BlackListTokenRepository{}
	resetPasswordToken := &mock.ResetPasswordTokenRepository{}

	s, err := NewTokenService(mockCfg, refreshTokenRepo, resetPasswordToken, blackListTokenRepository)
	if err != nil {
		panic(err)
	}

	return s
}
