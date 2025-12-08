package database

import (
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type Config struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	Database string `mapstructure:"database"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
}

func Load() *Config {
	const appCtx = "config.database.Load"
	var cfg Config
	if err := viper.Sub("database").Unmarshal(&cfg); err != nil {
		zap.L().Fatal(appCtx+": unmarshal error", zap.Error(err))
	}

	return &cfg
}
