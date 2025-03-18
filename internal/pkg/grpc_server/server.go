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
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server/interceptors/rate_limiter"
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
	rdb *redis.Client,
) error {
	addr := fmt.Sprintf(":%s", cfg.App.Port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	repositoryManager, err := repository_manager.NewRepositoryManager(db, rdb)
	if err != nil {
		return err
	}

	tokenSrv, err := token.NewTokenService(
		cfg,
		repositoryManager.RefreshTokenRepo,
		repositoryManager.ResetPasswordTokenRepo,
		repositoryManager.BlackListTokenRepo,
	)

	creds, err := credentials.NewCredentials(cfg)
	if err != nil {
		return err
	}

	grpcServer := grpc.NewServer(
		grpc.Creds(creds),
		grpc.ChainUnaryInterceptor(
			rate_limiter.NewRateLimitInterceptor(rdb),
			auth2.NewAuthInterceptor(tokenSrv),
		),
	)

	registerServices(grpcServer, log, tokenSrv, repositoryManager)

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
