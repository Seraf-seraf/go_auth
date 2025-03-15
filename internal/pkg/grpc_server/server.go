package grpc_server

import (
	"context"
	"crypto/tls"
	"fmt"
	"github.com/sirupsen/logrus"
	a "gitlab.event-horizon.systems/serafim/gen-go/auth"
	p "gitlab.event-horizon.systems/serafim/gen-go/ping"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/database"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/redis"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server/interceptors"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/repositories"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/auth"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/ping"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/token"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"net"
)

// StartServer Нужны сертификаты для подключения по tls
func StartServer(
	cfg *config.Config,
	db *database.DBClient,
	log *logrus.Logger,
	rdb *redis.Client,
) error {
	addr := fmt.Sprintf("%s:%s", cfg.AppHost, cfg.AppPort)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	refreshTokenRepo, resetPasswordTokenRepo, blackListTokenRepo, userRepo, err := createRepositories(db, rdb)
	if err != nil {
		return err
	}

	tokenSrv, err := token.NewTokenService(cfg, refreshTokenRepo, resetPasswordTokenRepo, blackListTokenRepo)
	if err != nil {
		return err
	}

	creds, err := getCredentials(cfg)
	if err != nil {
		return err
	}

	grpcServer := grpc.NewServer(
		grpc.Creds(creds),
		registerAuthInterceptor(blackListTokenRepo),
	)

	err = registerServices(grpcServer, log, tokenSrv, userRepo)
	if err != nil {
		return err
	}

	log.Printf("gRPC сервер запущен на адресе %s\n", addr)
	return grpcServer.Serve(lis)
}

func getCredentials(cfg *config.Config) (credentials.TransportCredentials, error) {
	serverCert, err := tls.LoadX509KeyPair(cfg.ServerCrtPath, cfg.ServerKeyPath)
	if err != nil {
		return nil, fmt.Errorf("ошибка при загрузке сертифкатов: %v", err)
	}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{serverCert},
		ClientAuth:   tls.NoClientCert,
	}

	return credentials.NewTLS(tlsConfig), nil
}

func registerAuthInterceptor(blackListTokenRepo repositories.BlackListTokenRepository) grpc.ServerOption {
	return grpc.UnaryInterceptor(func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		ctx = context.WithValue(ctx, "blackListTokenRepo", blackListTokenRepo)
		return interceptors.AuthInterceptor(ctx, req, info, handler)
	})
}

func createRepositories(
	db *database.DBClient,
	rdb *redis.Client,
) (
	repositories.RefreshTokenRepository,
	repositories.ResetPasswordTokenRepository,
	repositories.BlackListTokenRepository,
	repositories.UserRepository,
	error,
) {
	refreshTokenRepo, err := repositories.NewRefreshTokenRepository(db.DB)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	resetPasswordTokenRepo, err := repositories.NewResetPasswordTokenRepository(db.DB)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	blackListTokenRepo, err := repositories.NewBlackListTokenRepository(rdb)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	userRepo, err := repositories.NewUserRepository(db.DB)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	return refreshTokenRepo, resetPasswordTokenRepo, blackListTokenRepo, userRepo, nil
}

func registerServices(
	grpcServer *grpc.Server,
	log logrus.FieldLogger,
	tokenSrv *token.Service,
	userRepo repositories.UserRepository,
) error {
	a.RegisterAuthServer(grpcServer, auth.NewAuthService(tokenSrv, userRepo, log))
	p.RegisterPingServer(grpcServer, &ping.HealthCheck{})
	return nil
}
