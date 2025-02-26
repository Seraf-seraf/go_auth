package grpc_server

import (
	"context"
	"log"
	"net"

	sso "gitlab.event-horizon.systems/serafim/protoc/gen/go/sso"
	"google.golang.org/grpc"
)

type server struct {
	sso.UnimplementedSSOServiceServer
}

func (s *server) Ping(ctx context.Context, req *sso.PingRequest) (*sso.PingResponse, error) {
	return &sso.PingResponse{Message: "pong"}, nil
}

func StartServer() error {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		return err
	}

	grpcServer := grpc.NewServer()
	sso.RegisterSSOServiceServer(grpcServer, &server{})

	log.Println("gRPC сервер запущен на порту 50051")
	return grpcServer.Serve(lis)
}
