package redis

import "gitlab.event-horizon.systems/serafim/ritm-sso/internal/utils"

type Config struct {
	Host                 string
	Port                 string
	TlsPort              string
	Password             string
	ClientPrivateKeyPath string
	ClientPublicKeyPath  string
}

func Load() *Config {
	return &Config{
		Host:                 utils.GetEnvString("REDIS_HOST", "localhost"),
		Port:                 utils.GetEnvString("REDIS_PORT", "0"),
		TlsPort:              utils.GetEnvString("REDIS_TLS_PORT", "6379"),
		Password:             utils.GetEnvString("REDISCLI_AUTH", ""),
		ClientPrivateKeyPath: utils.GetEnvString("REDIS_CLIENT_PRIVATE_KEY_PATH", ""),
		ClientPublicKeyPath:  utils.GetEnvString("REDIS_CLIENT_PUBLIC_KEY_PATH", ""),
	}
}
