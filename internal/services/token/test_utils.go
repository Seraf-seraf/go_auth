package token

import (
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/repositories"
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

	refreshTokenRepo := &repositories.MockRefreshTokenRepository{}
	blackListTokenRepository := &repositories.MockBlackListTokenRepository{}
	resetPasswordToken := &repositories.MockResetPasswordTokenRepository{}

	s, err := NewTokenService(mockCfg, refreshTokenRepo, resetPasswordToken, blackListTokenRepository)
	if err != nil {
		panic(err)
	}

	return s
}
