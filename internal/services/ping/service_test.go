package ping_test

import (
	"context"
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/test_utils/feature"
	"gitlab.event-horizon.systems/serafim/sso_grpc_definitions/gen/ping"
	"google.golang.org/grpc"
	"testing"
)

func TestPing(t *testing.T) {
	testServer := feature.NewTestServer(t)
	testServer.Serve(t)
	defer testServer.Close(t)

	conn := feature.NewTestClientConn(t)
	defer func(conn *grpc.ClientConn) {
		assert.NoError(t, conn.Close())
	}(conn)

	client := ping.NewPingClient(conn)

	req := &ping.PingRequest{}
	resp, err := client.Ping(context.Background(), req)
	assert.NoError(t, err)
	assert.Equal(t, "pong", resp.GetMessage())
}
