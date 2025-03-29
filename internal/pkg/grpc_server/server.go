package grpc_server

import (
	"crypto/tls"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/credentials"
	auth2 "gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server/interceptors/auth"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server/interceptors/throttle"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/repositories/manager/repository_manager"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/auth"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/database"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/ping"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/redis"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/token"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/utils"
	a "gitlab.event-horizon.systems/serafim/sso_grpc_definitions/gen/auth"
	p "gitlab.event-horizon.systems/serafim/sso_grpc_definitions/gen/ping"
	"google.golang.org/grpc"
)

func NewServer(
	cfg *config.Config,
	db *database.Client,
	redisClient *redis.Client,
) (*grpc.Server, error) {
	repositoryManager, err := repository_manager.NewRepositoryManager(db, redisClient)
	if err != nil {
		return nil, err
	}

	privateKey, publicKey, err := utils.ParsePemKeys(cfg.Jwt.PrivateKeyPath, cfg.Jwt.PublicKeyPath)
	if err != nil {
		return nil, err
	}

	tokenService, err := token.NewTokenService(
		cfg,
		repositoryManager.RefreshTokenRepo,
		repositoryManager.ResetPasswordTokenRepo,
		repositoryManager.BlackListTokenRepo,
		privateKey,
		publicKey,
	)

	creds, err := credentials.NewCredentials(cfg.GrpcServer.PublicKeyPath, cfg.GrpcServer.PrivateKeyPath, tls.NoClientCert, true)
	if err != nil {
		return nil, err
	}

	throttleInterceptor, err := throttle.NewInterceptor(cfg, redisClient)
	if err != nil {
		return nil, err
	}

	authInterceptor, err := auth2.NewInterceptor(cfg, redisClient, tokenService)
	if err != nil {
		return nil, err
	}

	grpcServer := grpc.NewServer(
		grpc.Creds(creds),
		grpc.ChainUnaryInterceptor(
			throttleInterceptor,
			authInterceptor,
		),
	)

	registerServices(grpcServer, tokenService, repositoryManager)

	return grpcServer, nil
}

func registerServices(
	grpcServer *grpc.Server,
	tokenService *token.Service,
	repositoryManager *repository_manager.RepositoryManager,
) {
	a.RegisterAuthServer(grpcServer, auth.NewService(tokenService, repositoryManager.UserRepo))
	p.RegisterPingServer(grpcServer, &ping.Service{})
}
