package grpc_server

import (
	"crypto/tls"
	"fmt"
	a "gitlab.event-horizon.systems/serafim/gen-go/auth"
	p "gitlab.event-horizon.systems/serafim/gen-go/ping"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/logger"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/auth"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/ping"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"net"
)

// StartServer Нужны сертификаты для подключения по tls
func StartServer(cfg *config.Config) error {
	log := logger.GetLogger(cfg)

	addr := fmt.Sprintf("%s:%s", cfg.AppHost, cfg.AppPort)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}

	creds, err := getCredentials(cfg)
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer(grpc.Creds(creds))
	a.RegisterAuthServer(grpcServer, auth.NewAuthService(cfg))
	p.RegisterPingServer(grpcServer, &ping.HealthCheck{})

	log.Printf("gRPC сервер запущен на адресу %s\n", addr)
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
