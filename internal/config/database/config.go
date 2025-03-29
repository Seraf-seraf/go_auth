package database

import (
	"fmt"
	"github.com/spf13/viper"
)

type Config struct {
	Host                 string `mapstructure:"host"`
	Port                 string `mapstructure:"port"`
	Database             string `mapstructure:"database"`
	Username             string `mapstructure:"username"`
	Password             string `mapstructure:"password"`
	ClientPrivateKeyPath string `mapstructure:"client_private_key_path"`
	ClientPublicKeyPath  string `mapstructure:"client_public_key_path"`
	SslMode              string `mapstructure:"ssl_mode"`
}

func Load() *Config {
	var cfg Config
	if err := viper.Sub("database").Unmarshal(&cfg); err != nil {
		fmt.Printf("Unmarshal error: %v\n", err)
		panic(err.Error())
	}

	return &cfg
}
