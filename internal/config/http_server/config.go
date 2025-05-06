package http_server

import (
	"github.com/spf13/viper"
)

type Config struct {
	Domain             string `mapstructure:"domain"`
	Host               string `mapstructure:"host"`
	Port               string `mapstructure:"port"`
	RequestPerMin      int    `mapstructure:"request_per_min"`
	PrivateKeyPath     string `mapstructure:"private_key_path"`
	PublicKeyPath      string `mapstructure:"public_key_path"`
	InsecureSkipVerify bool   `mapstructure:"insecure_skip_verify"`
}

func Load() *Config {
	var cfg Config
	if err := viper.Sub("http_server").Unmarshal(&cfg); err != nil {
		panic(err.Error())
	}
	return &cfg
}
