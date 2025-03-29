package api_gateway

import "gitlab.event-horizon.systems/serafim/ritm-sso/internal/utils"

type Config struct {
	PrivateKeyPath string
	PublicKeyPath  string
}

func Load() *Config {
	return &Config{
		PrivateKeyPath: utils.GetEnvString("GATEWAY_PRIVATE_KEY_PATH", ""),
		PublicKeyPath:  utils.GetEnvString("GATEWAY_PUBLIC_KEY_PATH", ""),
	}
}
