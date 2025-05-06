package config

import (
	"fmt"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/auth"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/database"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/http_server"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/mailer"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/redis"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/token"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/utils"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"log"
	"os"
	"path/filepath"
	"sync"
)

var (
	cfg  *Config
	once sync.Once
)

type Config struct {
	Auth       *auth.Config
	Database   *database.Config
	HttpServer *http_server.Config
	Token      *token.Config
	Redis      *redis.Config
	Mailer     *mailer.Config
}

var ErrConfigIsNil = status.Error(codes.Internal, "config is nil")

func MustLoad() *Config {
	once.Do(func() {
		path, err := utils.GetPathFromProjectRoot(".env")
		if err != nil {
			log.Fatal(err)
		}

		if err = godotenv.Load(path); err != nil {
			log.Fatalf("Ошибка загрузки .env: %v", err)
		}

		env := os.Getenv("APP_ENV")
		if env == "" {
			log.Fatal("APP_ENV must be set")
		}

		path, err = utils.GetPathFromProjectRoot("configs")
		if err != nil {
			log.Fatal(err)
		}

		configPath := filepath.Join(
			path,
			fmt.Sprintf("config.%s.yaml", env),
		)
		viper.SetConfigFile(configPath)
		viper.SetConfigType("yaml")

		if err = viper.ReadInConfig(); err != nil {
			log.Fatalf("Ошибка чтения конфига: %v", err)
		}

		cfg = &Config{
			Auth:       auth.Load(),
			Database:   database.Load(),
			HttpServer: http_server.Load(),
			Token:      token.Load(),
			Redis:      redis.Load(),
			Mailer:     mailer.Load(),
		}
	})

	return cfg
}
