package credentials

import (
	"crypto/tls"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/status"
)

func NewCredentials(cfg *config.Config) (credentials.TransportCredentials, error) {
	serverCert, err := tls.LoadX509KeyPair(cfg.Keys.ServerPublicKeyPath, cfg.Keys.ServerPrivateKeyPath)
	if err != nil {
		return nil, status.Errorf(codes.ResourceExhausted, "ошибка при загрузке сертифкатов: %v", err)
	}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{serverCert},
		ClientAuth:   tls.NoClientCert,
	}

	return credentials.NewTLS(tlsConfig), nil
}
