package config

import (
	"os"
	"path/filepath"
	"sync"

	"github.com/spf13/viper"
	"go.uber.org/zap"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/auth"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/database"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/http_server"
	logcfg "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/log"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/redis"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/token"
	pkgerrors "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/errors"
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
	Logger     *logcfg.Config
}

var ErrConfigIsNil = pkgerrors.NewInternalError("config is nil")

func MustLoad() *Config {
	const appCtx = "config.MustLoad"
	once.Do(func() {
		configPath := resolveConfigPath()
		viper.SetConfigFile(configPath)
		viper.SetConfigType("yaml")

		if err := viper.ReadInConfig(); err != nil {
			zap.L().Fatal(appCtx+": failed to read config", zap.Error(err))
		}

		cfg = &Config{
			Auth:       auth.Load(),
			Database:   database.Load(),
			HttpServer: http_server.Load(),
			Token:      token.Load(),
			Redis:      redis.Load(),
			Logger:     logcfg.Load(),
		}
	})

	return cfg
}

func resolveConfigPath() string {
	const appCtx = "config.resolveConfigPath"
	for _, dir := range candidateDirs() {
		path := filepath.Join(dir, "configs", "config.yaml")
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}

	zap.L().Fatal(appCtx + ": configs/config.yaml not found relative to working directory or executable")
	return ""
}

func candidateDirs() []string {
	seen := make(map[string]struct{})
	var dirs []string

	addDir := func(dir string) {
		if dir == "" {
			return
		}
		for {
			dir = filepath.Clean(dir)
			if _, ok := seen[dir]; !ok {
				seen[dir] = struct{}{}
				dirs = append(dirs, dir)
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}

	if wd, err := os.Getwd(); err == nil {
		addDir(wd)
	}

	if execPath, err := os.Executable(); err == nil {
		addDir(filepath.Dir(execPath))
	}

	return dirs
}
