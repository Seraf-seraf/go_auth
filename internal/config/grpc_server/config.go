package grpc_server

import "gitlab.event-horizon.systems/serafim/ritm-sso/internal/utils"

type Config struct {
	Env            string
	Host           string
	Port           string
	LogLevel       string
	ReqPerMinute   int
	PrivateKeyPath string
	PublicKeyPath  string
}

func Load() *Config {
	return &Config{
		Env:            utils.GetEnvString("APP_ENV", "dev"),
		Host:           utils.GetEnvString("APP_HOST", "localhost"),
		Port:           utils.GetEnvString("APP_GRPC_PORT", "50051"),
		LogLevel:       utils.GetEnvString("LOG_LEVEL", "Info"),
		ReqPerMinute:   utils.GetEnvInt("REQUEST_PER_MIN", 50),
		PrivateKeyPath: utils.GetEnvString("PRIVATE_GRPC_SERVER_KEY", ""),
		PublicKeyPath:  utils.GetEnvString("PUBLIC_GRPC_SERVER_KEY", ""),
	}
}
