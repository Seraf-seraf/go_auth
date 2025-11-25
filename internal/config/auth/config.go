package auth

import (
	"time"

	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type Config struct {
	MaxAttempts          int           `mapstructure:"max_attempts"`
	PasswordHistoryLimit int           `mapstructure:"password_history_limit"`
	MinPasswordAge       time.Duration `mapstructure:"min_password_age"`
	MaxPasswordAge       time.Duration `mapstructure:"max_password_age"`
}

func Load() *Config {
	const appCtx = "config.auth.Load"
	var cfg Config
	if err := viper.Sub("auth").Unmarshal(&cfg); err != nil {
		zap.L().Fatal(appCtx+": unmarshal error", zap.Error(err))
	}

	return &cfg
}
