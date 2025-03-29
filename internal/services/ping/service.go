package ping

import (
	"context"
	p "gitlab.event-horizon.systems/serafim/sso_grpc_definitions/gen/ping"
)

type Service struct {
	p.PingServer
}

func (s *Service) Ping(context.Context, *p.PingRequest) (*p.PingResponse, error) {
	return &p.PingResponse{Message: "pong"}, nil
}
