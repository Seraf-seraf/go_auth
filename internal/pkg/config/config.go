package config

import (
	"fmt"
	"github.com/joho/godotenv"
	"os"
	"sync"
)

type Config struct {
	AppEnv            string
	AppHost           string
	AppPort           string
	DBHost            string
	DBPort            string
	DBDatabase        string
	DBUsername        string
	DBPassword        string
	LogLevel          string
	ServerCrtPath     string
	ServerKeyPath     string
	JWTPrivateKeyPath string
	JWTPublicKeyPath  string
	RedisHost         string
	RedisPort         string
	RedisPassword     string
}

var (
	Cfg  *Config
	once sync.Once
)

func MustLoad() *Config {
	once.Do(func() {
		err := godotenv.Load()
		if err != nil {
			panic(fmt.Errorf("ошибка загрузки .env: %v", err))
		}

		Cfg = &Config{
			AppEnv:            getEnv("APP_ENV", "dev"),
			AppHost:           getEnv("APP_HOST", "localhost"),
			AppPort:           getEnv("APP_PORT", "50051"),
			DBHost:            getEnv("DB_HOST", "localhost"),
			DBPort:            getEnv("DB_PORT", "5432"),
			DBDatabase:        getEnv("DB_DATABASE", "postgres"),
			DBUsername:        getEnv("DB_USERNAME", "postgres"),
			DBPassword:        getEnv("DB_PASSWORD", "postgres"),
			LogLevel:          getEnv("LOG_LEVEL", "Info"),
			ServerCrtPath:     getEnv("SERVER_CRT_PATH", ""),
			ServerKeyPath:     getEnv("SERVER_KEY_PATH", ""),
			JWTPrivateKeyPath: getEnv("JWT_SECRET_KEY", ""),
			JWTPublicKeyPath:  getEnv("JWT_PUBLIC_KEY", ""),
			RedisHost:         getEnv("REDIS_HOST", "localhost"),
			RedisPort:         getEnv("REDIS_PORT", "6379"),
			RedisPassword:     getEnv("REDIS_PASSWORD", ""),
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
