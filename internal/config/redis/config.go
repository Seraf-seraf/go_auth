package redis

import (
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type Config struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	Password string `mapstructure:"password"`
}

func Load() *Config {
	const appCtx = "config.redis.Load"
	var cfg Config
	if err := viper.Sub("redis").Unmarshal(&cfg); err != nil {
		zap.L().Fatal(appCtx+": unmarshal error", zap.Error(err))
	}
	return &cfg
}
