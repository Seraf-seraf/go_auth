package ping

import (
	"context"
	p "gitlab.event-horizon.systems/serafim/gen-go/ping"
)

type HealthCheck struct {
	p.PingServer
}

func (s *HealthCheck) Ping(context.Context, *p.PingRequest) (*p.PingResponse, error) {
	return &p.PingResponse{Message: "pong"}, nil
}
