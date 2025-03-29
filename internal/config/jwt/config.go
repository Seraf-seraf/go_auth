package jwt

import "gitlab.event-horizon.systems/serafim/ritm-sso/internal/utils"

type Config struct {
	PrivateKeyPath string
	PublicKeyPath  string
}

func Load() *Config {
	return &Config{
		PrivateKeyPath: utils.GetEnvString("JWT_PRIVATE_KEY", ""),
		PublicKeyPath:  utils.GetEnvString("JWT_PUBLIC_KEY", ""),
	}
}
