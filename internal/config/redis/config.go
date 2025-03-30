package redis

import (
	"github.com/spf13/viper"
)

type Config struct {
	Host                 string `mapstructure:"host"`
	Port                 string `mapstructure:"port"`
	TlsPort              string `mapstructure:"tls_port"`
	Password             string `mapstructure:"password"`
	ClientPrivateKeyPath string `mapstructure:"client_private_key_path"`
	ClientPublicKeyPath  string `mapstructure:"client_public_key_path"`
	InsecureSkipVerify   bool   `mapstructure:"insecure_skip_verify"`
}

func Load() *Config {
	var cfg Config
	if err := viper.Sub("redis").Unmarshal(&cfg); err != nil {
		panic(err.Error())
	}
	return &cfg
}
