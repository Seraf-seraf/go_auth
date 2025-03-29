package grpc_server

import (
	"github.com/sirupsen/logrus"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/database"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/redis"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server/credentials"
	auth2 "gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server/interceptors/auth"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server/interceptors/throttle"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/utils"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/repositories/repository_manager"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/auth"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/ping"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/token"
	a "gitlab.event-horizon.systems/serafim/sso_grpc_definitions/gen/auth"
	p "gitlab.event-horizon.systems/serafim/sso_grpc_definitions/gen/ping"
	"google.golang.org/grpc"
)

func NewServer(
	cfg *config.Config,
	db *database.Client,
	log logrus.FieldLogger,
	redisClient *redis.Client,
) (*grpc.Server, error) {
	repositoryManager, err := repository_manager.NewRepositoryManager(db, redisClient)
	if err != nil {
		return nil, err
	}

	privateKey, publicKey, err := utils.ParsePemKeys(cfg.Keys.JWTPrivateKeyPath, cfg.Keys.JWTPublicKeyPath)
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

	creds, err := credentials.NewCredentials(cfg)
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

	registerServices(grpcServer, log, tokenService, repositoryManager)

	return grpcServer, nil
}

func registerServices(
	grpcServer *grpc.Server,
	log logrus.FieldLogger,
	tokenService *token.Service,
	repositoryManager *repository_manager.RepositoryManager,
) {
	a.RegisterAuthServer(grpcServer, auth.NewService(tokenService, repositoryManager.UserRepo, log))
	p.RegisterPingServer(grpcServer, &ping.Service{})
}
