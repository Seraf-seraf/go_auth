package token

import (
	"github.com/spf13/viper"
	"time"
)

type Config struct {
	AccessTTL             time.Duration `mapstructure:"access_ttl"`
	RefreshTTL            time.Duration `mapstructure:"refresh_ttl"`
	RefreshTokenLimit     int           `mapstructure:"refresh_token_limit"`
	JwkTTL                time.Duration `mapstructure:"jwk_ttl"`
	ResetPasswordTokenTTL time.Duration `mapstructure:"reset_password_token_ttl"`
}

func Load() *Config {
	var cfg Config
	if err := viper.Sub("tokens").Unmarshal(&cfg); err != nil {
		panic(err.Error())
	}
	return &cfg
}
