package config

import (
	"github.com/joho/godotenv"
	"os"
	"sync"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBDatabase string
	DBUsername string
	DBPassword string
	LogLevel   string
}

var (
	Cfg  *Config
	once sync.Once
)

func LoadConfig() *Config {
	once.Do(func() {
		err := godotenv.Load()
		if err != nil {
			panic(err)
		}

		Cfg = &Config{
			DBHost:     getEnv("DB_HOST", "localhost"),
			DBPort:     getEnv("DB_PORT", "5432"),
			DBDatabase: getEnv("DB_DATABASE", "postgres"),
			DBUsername: getEnv("DB_USERNAME", "postgres"),
			DBPassword: getEnv("DB_PASSWORD", "postgres"),
			LogLevel:   getEnv("LOG_LEVEL", "Info"),
		}
	})

	return Cfg
}

func getEnv(key string, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}

	return defaultValue
}
