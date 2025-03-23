package token

import (
	"context"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/repositories"
	"os"
	"testing"
)

var (
	refreshTokenRepo         repositories.RefreshTokenRepository
	blackListTokenRepository repositories.BlackListTokenRepository
	resetPasswordToken       repositories.ResetPasswordTokenRepository
	mockCfg                  *config.Config
)

func TestMain(m *testing.M) {
	if _, err := os.Stat("./testdata/key.test"); os.IsNotExist(err) {
		panic(err)
	}

	if _, err := os.Stat("./testdata/crt.test"); os.IsNotExist(err) {
		panic(err)
	}

	refreshTokenRepo = &repositories.MockRefreshTokenRepository{}
	blackListTokenRepository = &repositories.MockBlackListTokenRepository{}
	resetPasswordToken = &repositories.MockResetPasswordTokenRepository{}
	mockCfg = &config.Config{
		App: config.AppConfig{
			Host: "localhost_test",
		},
		Keys: config.KeysConfig{
			JWTPrivateKeyPath: "./testdata/key.test",
			JWTPublicKeyPath:  "./testdata/crt.test",
		},
	}

	os.Exit(m.Run())
}

func TestNewTokenService(t *testing.T) {
	_, err := NewTokenService(mockCfg, refreshTokenRepo, resetPasswordToken, blackListTokenRepository)
	if err != nil {
		t.Fatalf("Токен сервис не был создан %v", err)
	}
}

func TestService_ExtractTokenFromContext(t *testing.T) {
	tests := []struct {
		name      string
		want      string
		expectErr bool
	}{
		{"Верный токен", "token", false},
		{"Ошибка извлечения токена", "token", true},
	}

	s, _ := NewTokenService(mockCfg, refreshTokenRepo, resetPasswordToken, blackListTokenRepository)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ctx = context.Background()

			if !tt.expectErr {
				ctx = context.WithValue(context.Background(), "token", tt.want)
			}

			v, err := s.ExtractTokenFromContext(ctx)
			if (err != nil) != tt.expectErr {
				t.Errorf("ExtractTokenFromContext() error = %v, expectErr %v", err, tt.expectErr)
			}

			if err == nil && v != tt.want {
				t.Errorf("ExtractTokenFromContext() got = %v, want %v", v, tt.want)
			}

			if err != nil && !tt.expectErr {
				t.Errorf("ExtractTokenFromContext() error = %v, expectErr %v", err, tt.expectErr)
			}
		})
	}

	ctx := context.WithValue(context.Background(), "token", "token")

	v, err := s.ExtractTokenFromContext(ctx)
	if err != nil {
		t.Errorf("токен не найден %v", err)
	}

	if v != "token" {
		t.Errorf("неправильно извлечен токен: %s", v)
	}
}
