package auth

import (
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/utils"
	"time"
)

type Config struct {
	MaxAttempts     int
	LockoutDuration time.Duration
}

func Load() *Config {
	return &Config{
		MaxAttempts:     utils.GetEnvInt("AUTH_MAX_ATTEMPTS", 5),
		LockoutDuration: time.Duration(utils.GetEnvInt("AUTH_LOCKAUT_DURATION_MIN", 10)) * time.Minute,
	}
}
