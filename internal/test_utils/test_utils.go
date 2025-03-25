package test_utils

import (
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	redis2 "gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/redis"
	auth2 "gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server/interceptors/auth"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server/interceptors/throttle"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/repositories/mock"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/token"
	"google.golang.org/grpc"
	"os"
)

func NewTestServer() *grpc.Server {
	tokenService := NewTestTokenService()
	mockCfg := &config.Config{}

	mr, err := miniredis.Run()
	if err != nil {
		panic(err)
	}
	defer mr.Close()

	redisClient := &redis2.Client{
		RDB: redis.NewClient(&redis.Options{
			Addr: mr.Addr(),
		}),
	}

	throttleInterceptor, err := throttle.NewInterceptor(mockCfg, redisClient)
	if err != nil {
		panic(err)
	}

	authInterceptor, err := auth2.NewInterceptor(mockCfg, redisClient, tokenService)
	if err != nil {
		panic(err)
	}

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			throttleInterceptor,
			authInterceptor,
		),
	)

	return grpcServer
}

func NewTestTokenService() *token.Service {
	if _, err := os.Stat("./testdata/key.test"); os.IsNotExist(err) {
		panic(err)
	}

	if _, err := os.Stat("./testdata/crt.test"); os.IsNotExist(err) {
		panic(err)
	}

	mockCfg := &config.Config{
		App: config.AppConfig{
			Host: "localhost_test",
		},
		Keys: config.KeysConfig{
			JWTPrivateKeyPath: "./testdata/key.test",
			JWTPublicKeyPath:  "./testdata/crt.test",
		},
	}

	refreshTokenRepo := mock.NewRefreshTokenRepository()
	blackListTokenRepository := mock.NewBlackListTokenRepository()
	resetPasswordToken := mock.ResetPasswordTokenRepository{}

	s, err := token.NewTokenService(mockCfg, refreshTokenRepo, resetPasswordToken, blackListTokenRepository)
	if err != nil {
		panic(err)
	}

	return s
}
