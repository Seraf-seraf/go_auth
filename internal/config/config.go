package config

import (
	"github.com/joho/godotenv"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/config/api_gateway"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/config/auth"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/config/database"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/config/grpc_server"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/config/http_server"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/config/jwt"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/config/redis"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"log"
	"sync"
)

var (
	cfg  *Config
	once sync.Once
)

type Config struct {
	ApiGateway *api_gateway.Config
	Auth       *auth.Config
	Database   *database.Config
	GrpcServer *grpc_server.Config
	HttpServer *http_server.Config
	Jwt        *jwt.Config
	Redis      *redis.Config
}

var ErrConfigIsNil = status.Error(codes.Internal, "config is nil")

func MustLoad() *Config {
	once.Do(func() {
		if err := godotenv.Load(); err != nil {
			log.Fatalf("Ошибка загрузки .env: %v", err)
		}

		cfg = &Config{
			ApiGateway: api_gateway.Load(),
			Auth:       auth.Load(),
			Database:   database.Load(),
			GrpcServer: grpc_server.Load(),
			HttpServer: http_server.Load(),
			Jwt:        jwt.Load(),
			Redis:      redis.Load(),
		}
	})

	return cfg
}
