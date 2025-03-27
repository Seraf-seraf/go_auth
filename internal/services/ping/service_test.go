package ping_test

import (
	"context"
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/serafim/gen-go/ping"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/test_utils/feature"
	"google.golang.org/grpc"
	"testing"
)

func TestPing(t *testing.T) {
	testServer := feature.NewTestServer(t)
	testServer.Serve(t)
	defer testServer.Close(t)

	conn := feature.NewTestClientConn(t)
	defer func(conn *grpc.ClientConn) {
		err := conn.Close()
		if err != nil {
			assert.NoError(t, err)
		}
	}(conn)

	client := ping.NewPingClient(conn)

	req := &ping.PingRequest{}
	resp, err := client.Ping(context.Background(), req)
	assert.NoError(t, err)
	assert.Equal(t, "pong", resp.GetMessage())
}
