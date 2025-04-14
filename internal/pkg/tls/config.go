package tls

import (
	"crypto/tls"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func NewConfig(
	publicKeyPath, privateKeyPath string,
	clientAuth tls.ClientAuthType,
	skipVerify bool,
) (*tls.Config, error) {
	serverCert, err := tls.LoadX509KeyPair(publicKeyPath, privateKeyPath)
	if err != nil {
		return nil, status.Errorf(codes.ResourceExhausted, "ошибка при загрузке сертифкатов: %v", err)
	}

	tlsConfig := &tls.Config{
		Certificates:       []tls.Certificate{serverCert},
		ClientAuth:         clientAuth,
		InsecureSkipVerify: skipVerify,
	}

	return tlsConfig, nil
}
