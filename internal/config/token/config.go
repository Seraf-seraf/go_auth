package token

import (
	"time"

	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type Config struct {
	AccessTTL             time.Duration `mapstructure:"access_ttl"`
	RefreshTTL            time.Duration `mapstructure:"refresh_ttl"`
	RefreshTokenLimit     int           `mapstructure:"refresh_token_limit"`
	JwkTTL                time.Duration `mapstructure:"jwk_ttl"`
	ClientAccessTTL       time.Duration `mapstructure:"client_access_ttl"`
	ResetPasswordTokenTTL time.Duration `mapstructure:"reset_password_token_ttl"`
}

func Load() *Config {
	const appCtx = "config.token.Load"
	var cfg Config
	if err := viper.Sub("tokens").Unmarshal(&cfg); err != nil {
		zap.L().Fatal(appCtx+": unmarshal error", zap.Error(err))
	}
	return &cfg
}
