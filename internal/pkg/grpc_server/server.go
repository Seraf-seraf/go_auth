package grpc_server

import (
	"context"
	"crypto/tls"
	"github.com/sirupsen/logrus"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/config"
	auth2 "gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server/interceptors/auth"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server/interceptors/throttle"
	tls2 "gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/tls"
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
	credentials2 "google.golang.org/grpc/credentials"
	"log"
	"net"
	"time"
)

type Server struct {
	Server *grpc.Server
	cfg    *config.Config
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

	tlsConfig, err := tls2.NewConfig(
		cfg.GrpcServer.PublicKeyPath,
		cfg.GrpcServer.PrivateKeyPath,
		tls.NoClientCert,
		cfg.GrpcServer.InsecureSkipVerify,
	)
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
		grpc.Creds(credentials2.NewTLS(tlsConfig)),
		grpc.ChainUnaryInterceptor(
			throttleInterceptor,
			authInterceptor,
		),
	)

	registerServices(grpcServer, tokenService, repositoryManager)

	return &Server{
		Server: grpcServer,
		cfg:    cfg,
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
	log.Printf("gRPC сервер запущен на адресе %s", lis.Addr().String())
	if err := s.Server.Serve(lis); err != nil {
		log.Print(err)
	}
}

func (s *Server) GetListener() net.Listener {
	l, err := net.Listen("tcp", net.JoinHostPort("", s.cfg.GrpcServer.Port))
	if err != nil {
		log.Fatalf("Ошибка создания GRPC слушателя: %v", err)
	}

	return l
}

func registerServices(
	grpcServer *grpc.Server,
	tokenService *token.Service,
	repositoryManager *repository_manager.RepositoryManager,
) {
	a.RegisterAuthServer(grpcServer, auth.NewService(tokenService, repositoryManager.UserRepo))
	p.RegisterPingServer(grpcServer, &ping.Service{})
}
