package auth

import (
	"github.com/spf13/viper"
	"time"
)

type Config struct {
	MaxAttempts     int           `mapstructure:"max_attempts"`
	LockoutDuration time.Duration `mapstructure:"lockout_duration"`
}

func Load() *Config {
	var cfg Config
	if err := viper.Sub("auth").Unmarshal(&cfg); err != nil {
		panic(err.Error())
	}
	return &cfg
}
