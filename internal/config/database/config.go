package database

import (
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/utils"
)

type Config struct {
	Host                 string
	Port                 string
	Database             string
	Username             string
	Password             string
	ClientPrivateKeyPath string
	ClientPublicKeyPath  string
	SslMode              string
}

func Load() *Config {
	return &Config{
		Host:                 utils.GetEnvString("DB_HOST", "localhost"),
		Port:                 utils.GetEnvString("DB_PORT", "5432"),
		Database:             utils.GetEnvString("DB_DATABASE", "postgres"),
		Username:             utils.GetEnvString("DB_USERNAME", "postgres"),
		Password:             utils.GetEnvString("DB_PASSWORD", "postgres"),
		ClientPrivateKeyPath: utils.GetEnvString("DB_CLIENT_PRIVATE_KEY_PATH", ""),
		ClientPublicKeyPath:  utils.GetEnvString("DB_CLIENT_PUBLIC_KEY_PATH", ""),
		SslMode:              utils.GetEnvString("DB_SSL_MODE", "disable"),
	}
}
