package http_server

import (
	"github.com/spf13/viper"
)

type Config struct {
	PrivateKeyPath     string `mapstructure:"private_key_path"`
	PublicKeyPath      string `mapstructure:"public_key_path"`
	Port               string `mapstructure:"port"`
	InsecureSkipVerify bool   `mapstructure:"insecure_skip_verify"`
}

func Load() *Config {
	var cfg Config
	if err := viper.Sub("http_server").Unmarshal(&cfg); err != nil {
		panic(err.Error())
	}
	return &cfg
}
