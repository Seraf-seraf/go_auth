package credentials

import (
	"crypto/tls"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/status"
)

func NewCredentials(
	publicKeyPath, privateKeyPath string,
	clientAuth tls.ClientAuthType,
	skipVerify bool,
) (credentials.TransportCredentials, error) {
	serverCert, err := tls.LoadX509KeyPair(publicKeyPath, privateKeyPath)
	if err != nil {
		return nil, status.Errorf(codes.ResourceExhausted, "ошибка при загрузке сертифкатов: %v", err)
	}

	tlsConfig := &tls.Config{
		Certificates:       []tls.Certificate{serverCert},
		ClientAuth:         clientAuth,
		InsecureSkipVerify: skipVerify,
	}

	return credentials.NewTLS(tlsConfig), nil
}
