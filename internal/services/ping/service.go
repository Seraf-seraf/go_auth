package ping

import (
	"context"

	p "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/v2/gen/ping"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Service struct {
	p.PingServer
}

func (s *Service) Ping(_ context.Context, req *p.PingRequest) (*p.PingResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return &p.PingResponse{Message: "pong"}, nil
}
