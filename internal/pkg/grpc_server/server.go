package grpc_server

import (
	"fmt"
	"github.com/sirupsen/logrus"
	a "gitlab.event-horizon.systems/serafim/gen-go/auth"
	p "gitlab.event-horizon.systems/serafim/gen-go/ping"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/database"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/redis"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server/credentials"
	auth2 "gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server/interceptors/auth"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server/interceptors/throttle"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/repositories/repository_manager"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/auth"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/ping"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/token"
	"google.golang.org/grpc"
	"net"
)

// StartServer Нужны сертификаты для подключения по tls
func StartServer(
	cfg *config.Config,
	db *database.DBClient,
	log *logrus.Logger,
	redisClient *redis.Client,
) error {
	addr := fmt.Sprintf(":%s", cfg.App.Port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	repositoryManager, err := repository_manager.NewRepositoryManager(db, redisClient)
	if err != nil {
		return err
	}

	tokenService, err := token.NewTokenService(
		cfg,
		repositoryManager.RefreshTokenRepo,
		repositoryManager.ResetPasswordTokenRepo,
		repositoryManager.BlackListTokenRepo,
	)

	creds, err := credentials.NewCredentials(cfg)
	if err != nil {
		return err
	}

	throttleInterceptor, err := throttle.NewInterceptor(redisClient, cfg)
	if err != nil {
		return err
	}

	authInterceptor, err := auth2.NewInterceptor(cfg, redisClient, tokenService)
	if err != nil {
		return err
	}

	grpcServer := grpc.NewServer(
		grpc.Creds(creds),
		grpc.ChainUnaryInterceptor(
			throttleInterceptor,
			authInterceptor,
		),
	)

	registerServices(grpcServer, log, tokenService, repositoryManager)

	log.Printf("gRPC сервер запущен на адресе %s\n", addr)
	return grpcServer.Serve(lis)
}

func registerServices(
	grpcServer *grpc.Server,
	log logrus.FieldLogger,
	tokenSrv *token.Service,
	repositoryManager *repository_manager.RepositoryManager,
) {
	a.RegisterAuthServer(grpcServer, auth.NewAuthService(tokenSrv, repositoryManager.UserRepo, log))
	p.RegisterPingServer(grpcServer, &ping.HealthCheck{})
}
