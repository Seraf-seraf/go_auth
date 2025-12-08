package ping_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	service "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/grpc/ping"
	p "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/v1/ping"
)

func TestPingService_Ping(t *testing.T) {
	svc := &service.Service{}
	resp, err := svc.Ping(context.Background(), &p.PingRequest{})
	require.NoError(t, err)
	require.Equal(t, "pong", resp.Message)
}
