package http_server

import (
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type Config struct {
	Host          string `mapstructure:"host"`
	Port          string `mapstructure:"port"`
	RequestPerMin int    `mapstructure:"request_per_min"`
}

func Load() *Config {
	const appCtx = "config.http_server.Load"
	var cfg Config
	if err := viper.Sub("http_server").Unmarshal(&cfg); err != nil {
		zap.L().Fatal(appCtx+": unmarshal error", zap.Error(err))
	}
	return &cfg
}
