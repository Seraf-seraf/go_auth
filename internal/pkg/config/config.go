package config

import (
	"fmt"
	"github.com/joho/godotenv"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"os"
	"strconv"
	"sync"
	"time"
)

var (
	cfg  *Config
	once sync.Once
)

type Config struct {
	App     *AppConfig
	DB      *DBConfig
	Keys    *KeysConfig
	Redis   *RedisConfig
	Request *RequestConfig
	Auth    *AuthLimitConfig
}

type AppConfig struct {
	Env      string
	Host     string
	Port     string
	LogLevel string
}

type DBConfig struct {
	Host                 string
	Port                 string
	Database             string
	Username             string
	Password             string
	ClientPrivateKeyPath string
	ClientPublicKeyPath  string
	SslMode              string
}

type KeysConfig struct {
	ServerPublicKeyPath  string
	ServerPrivateKeyPath string
	JWTPrivateKeyPath    string
	JWTPublicKeyPath     string
}

type RedisConfig struct {
	Host                 string
	Port                 string
	TlsPort              string
	Password             string
	ClientPrivateKeyPath string
	ClientPublicKeyPath  string
}

type RequestConfig struct {
	ReqPerMinute int
}

type AuthLimitConfig struct {
	MaxAttempts     int
	LockoutDuration time.Duration
}

var ErrConfigIsNil = status.Error(codes.Internal, "config is nil")

func MustLoad() *Config {
	once.Do(func() {
		if err := godotenv.Load(); err != nil {
			panic(fmt.Errorf("ошибка загрузки .env: %v", err))
		}

		cfg = &Config{
			App: &AppConfig{
				Env:      getEnvString("APP_ENV", "dev"),
				Host:     getEnvString("APP_HOST", "localhost"),
				Port:     getEnvString("APP_PORT", "50001"),
				LogLevel: getEnvString("LOG_LEVEL", "Info"),
			},
			DB: &DBConfig{
				Host:                 getEnvString("DB_HOST", "localhost"),
				Port:                 getEnvString("DB_PORT", "5432"),
				Database:             getEnvString("DB_DATABASE", "postgres"),
				Username:             getEnvString("DB_USERNAME", "postgres"),
				Password:             getEnvString("DB_PASSWORD", "postgres"),
				ClientPrivateKeyPath: getEnvString("DB_CLIENT_PRIVATE_KEY_PATH", ""),
				ClientPublicKeyPath:  getEnvString("DB_CLIENT_PUBLIC_KEY_PATH", ""),
				SslMode:              getEnvString("DB_SSL_MODE", "disable"),
			},
			Keys: &KeysConfig{
				ServerPublicKeyPath:  getEnvString("SERVER_PUBLIC_KEY_PATH", ""),
				ServerPrivateKeyPath: getEnvString("SERVER_PRIVATE_KEY_PATH", ""),
				JWTPrivateKeyPath:    getEnvString("JWT_PRIVATE_KEY", ""),
				JWTPublicKeyPath:     getEnvString("JWT_PUBLIC_KEY", ""),
			},
			Redis: &RedisConfig{
				Host:                 getEnvString("REDIS_HOST", "localhost"),
				Port:                 getEnvString("REDIS_PORT", "0"),
				TlsPort:              getEnvString("REDIS_TLS_PORT", "6379"),
				Password:             getEnvString("REDISCLI_AUTH", ""),
				ClientPrivateKeyPath: getEnvString("REDIS_CLIENT_PRIVATE_KEY_PATH", ""),
				ClientPublicKeyPath:  getEnvString("REDIS_CLIENT_PUBLIC_KEY_PATH", ""),
			},
			Request: &RequestConfig{
				ReqPerMinute: getEnvInt("REQUEST_PER_MIN", 50),
			},
			Auth: &AuthLimitConfig{
				MaxAttempts:     getEnvInt("AUTH_MAX_ATTEMPTS", 5),
				LockoutDuration: time.Duration(getEnvInt("AUTH_LOCKAUT_DURATION_MIN", 10)) * time.Minute,
			},
		}
	})

	return cfg
}

func getEnvString(key string, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}

	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}

	return defaultValue
}
