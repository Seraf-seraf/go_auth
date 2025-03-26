package unit

import (
	"crypto/rand"
	"crypto/rsa"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	redis2 "gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/redis"
	auth2 "gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server/interceptors/auth"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server/interceptors/throttle"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/repositories/mock"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/token"
	"google.golang.org/grpc"
)

func NewTestServer(mockCfg *config.Config, tokenService *token.Service, redisClient *redis2.Client) *grpc.Server {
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

func NewTestTokenService(mockCfg *config.Config) *token.Service {
	refreshTokenRepo := mock.NewRefreshTokenRepository()
	blackListTokenRepository := mock.NewBlackListTokenRepository()
	resetPasswordToken := mock.ResetPasswordTokenRepository{}

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	publicKey := &privateKey.PublicKey

	s, err := token.NewTokenService(
		mockCfg,
		refreshTokenRepo,
		resetPasswordToken,
		blackListTokenRepository,
		privateKey,
		publicKey,
	)
	if err != nil {
		panic(err)
	}

	return s
}
