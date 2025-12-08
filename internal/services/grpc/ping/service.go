package ping

import (
	"context"

	pkgerrors "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/errors"
	p "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/v1/ping"
	"google.golang.org/grpc/codes"
)

type Service struct {
	p.PingServer
}

func (s *Service) Ping(_ context.Context, req *p.PingRequest) (*p.PingResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, pkgerrors.NewAuthError(codes.InvalidArgument, err.Error()).GRPCError()
	}

	return &p.PingResponse{Message: "pong"}, nil
}
