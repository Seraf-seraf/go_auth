package auth

import (
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	MaxAttempts          int           `mapstructure:"max_attempts"`
	PasswordHistoryLimit int           `mapstructure:"password_history_limit"`
	MinPasswordAge       time.Duration `mapstructure:"min_password_age"`
	MaxPasswordAge       time.Duration `mapstructure:"max_password_age"`
}

func Load() *Config {
	var cfg Config
	if err := viper.Sub("auth").Unmarshal(&cfg); err != nil {
		panic(err.Error())
	}
	return &cfg
}
