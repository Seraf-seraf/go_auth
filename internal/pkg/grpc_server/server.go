package grpc_server

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/app/auth_service"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/logger"
	"google.golang.org/grpc/credentials"
	"net"
	"os"

	c "gitlab.event-horizon.systems/serafim/gen-go/contracts"
	"google.golang.org/grpc"
)

func StartServer() error {
	log := logger.GetLogger()

	addr := fmt.Sprintf("%s:%s", config.Cfg.AppHost, config.Cfg.AppPort)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}

	creds, err := getCredentials()
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer(grpc.Creds(creds))
	c.RegisterAuthServer(grpcServer, &auth_service.AuthService{})

	log.Printf("gRPC сервер запущен на адресу %s\n", addr)
	return grpcServer.Serve(lis)
}

func getCredentials() (credentials.TransportCredentials, error) {
	serverCert, err := tls.LoadX509KeyPair(config.Cfg.ServerCrtPath, config.Cfg.ServerKeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load server certificates: %v", err)
	}

	caCert, err := os.ReadFile(config.Cfg.CenterAuthenticationCrtPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load CA certificate: %v", err)
	}

	caCertPool := x509.NewCertPool()
	if !caCertPool.AppendCertsFromPEM(caCert) {
		return nil, fmt.Errorf("failed to append CA certificate to pool")
	}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{serverCert},
		ClientCAs:    caCertPool,
		ClientAuth:   getClientAuthType(config.Cfg.RequireClientCrt),
	}

	return credentials.NewTLS(tlsConfig), nil
}

func getClientAuthType(requireCert bool) tls.ClientAuthType {
	if requireCert {
		return tls.RequireAndVerifyClientCert
	}
	return tls.VerifyClientCertIfGiven
}
