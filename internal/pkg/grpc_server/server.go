package grpc_server

import (
	"fmt"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/app/auth_service"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/logger"
	"net"

	c "gitlab.event-horizon.systems/serafim/gen-go/contracts"
	"google.golang.org/grpc"
)

func StartServer() error {
	log := logger.GetLogger()

	addr := fmt.Sprintf("%s:%s", config.Cfg.DBHost, config.Cfg.DBPort)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	grpcServer := grpc.NewServer()
	c.RegisterAuthServer(grpcServer, &auth_service.AuthService{})

	log.Printf("gRPC сервер запущен на адресу %s\n", addr)
	return grpcServer.Serve(lis)
}
