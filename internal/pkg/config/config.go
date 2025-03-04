package config

import (
	"github.com/joho/godotenv"
	"os"
	"strconv"
	"sync"
)

type Config struct {
	EnvPath                     string
	AppEnv                      string
	AppHost                     string
	AppPort                     string
	DBHost                      string
	DBPort                      string
	DBDatabase                  string
	DBUsername                  string
	DBPassword                  string
	LogLevel                    string
	ServerCrtPath               string
	ServerKeyPath               string
	CenterAuthenticationCrtPath string
	RequireClientCrt            bool
}

var (
	Cfg  *Config
	once sync.Once
)

func MustConfig() *Config {
	once.Do(func() {
		err := godotenv.Load()
		if err != nil {
			panic(err)
		}

		Cfg = &Config{
			EnvPath:                     getEnv("ENV_PATH", "./.env"),
			AppEnv:                      getEnv("APP_ENV", "dev"),
			AppHost:                     getEnv("APP_HOST", "localhost"),
			AppPort:                     getEnv("APP_PORT", "50051"),
			DBHost:                      getEnv("DB_HOST", "localhost"),
			DBPort:                      getEnv("DB_PORT", "5432"),
			DBDatabase:                  getEnv("DB_DATABASE", "postgres"),
			DBUsername:                  getEnv("DB_USERNAME", "postgres"),
			DBPassword:                  getEnv("DB_PASSWORD", "postgres"),
			LogLevel:                    getEnv("LOG_LEVEL", "Info"),
			ServerCrtPath:               getEnv("SERVER_CRT_PATH", ""),
			ServerKeyPath:               getEnv("SERVER_KEY_PATH", ""),
			CenterAuthenticationCrtPath: getEnv("CENTER_AUTHENTICATION_CRT_PATH", ""),
			RequireClientCrt:            getEnvBool("REQUIRE_CLIENT_CRT", false),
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

func getEnvBool(key string, defaultValue bool) bool {
	if value, exists := os.LookupEnv(key); exists {
		result, _ := strconv.ParseBool(value)
		return result
	}

	return defaultValue
}
