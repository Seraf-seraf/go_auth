package http_server

import (
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/utils"
)

type Config struct {
	PrivateKeyPath string
	PublicKeyPath  string
	Port           string
}

func Load() *Config {
	return &Config{
		PrivateKeyPath: utils.GetEnvString("HTTP_PRIVATE_KEY_PATH", ""),
		PublicKeyPath:  utils.GetEnvString("HTTP_PUBLIC_KEY_PATH", ""),
		Port:           utils.GetEnvString("HTTP_PORT", ""),
	}
}
