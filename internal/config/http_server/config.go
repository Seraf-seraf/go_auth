package http_server

import (
	"github.com/spf13/viper"
)

type Config struct {
	Host          string `mapstructure:"host"`
	Port          string `mapstructure:"port"`
	RequestPerMin int    `mapstructure:"request_per_min"`
}

func Load() *Config {
	var cfg Config
	if err := viper.Sub("http_server").Unmarshal(&cfg); err != nil {
		panic(err.Error())
	}
	return &cfg
}
