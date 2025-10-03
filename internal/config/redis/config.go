package redis

import (
	"github.com/spf13/viper"
)

type Config struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	Password string `mapstructure:"password"`
}

func Load() *Config {
	var cfg Config
	if err := viper.Sub("redis").Unmarshal(&cfg); err != nil {
		panic(err.Error())
	}
	return &cfg
}
