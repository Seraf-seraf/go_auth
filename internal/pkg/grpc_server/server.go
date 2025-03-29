package grpc_server

import (
	"context"
	"crypto/tls"
	"github.com/sirupsen/logrus"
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
	"net"
	"time"
)

type Server struct {
	Server *grpc.Server
}

func NewServer(
	cfg *config.Config,
	db *database.Client,
	redisClient *redis.Client,
) (*Server, error) {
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

	return &Server{
		Server: grpcServer,
	}, nil
}

func (s *Server) Close(log logrus.FieldLogger) {
	log.Println("Завершение работы...")

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	stopped := make(chan struct{})
	go func() {
		s.Server.GracefulStop()
		close(stopped)
	}()

	select {
	case <-stopped:
		log.Println("Работа сервера завершена")
	case <-ctx.Done():
		log.Println("Работа сервера завершена принудительно")
	}
}

func (s *Server) Serve(lis net.Listener, log logrus.FieldLogger) {
	addr := lis.Addr().String()

	log.Printf("gRPC сервер запущен на адресе %s", addr)
	if err := s.Server.Serve(lis); err != nil {
		log.Fatalf("Ошибка запуска gRPC сервера: %v", err)
	}
}

func registerServices(
	grpcServer *grpc.Server,
	tokenService *token.Service,
	repositoryManager *repository_manager.RepositoryManager,
) {
	a.RegisterAuthServer(grpcServer, auth.NewService(tokenService, repositoryManager.UserRepo))
	p.RegisterPingServer(grpcServer, &ping.Service{})
}
