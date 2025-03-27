package ping_test

import (
	"context"
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/serafim/gen-go/ping"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/test_utils/feature"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"testing"
)

func TestPing(t *testing.T) {
	testServer := feature.NewTestServer(t)
	testServer.Serve(t)
	defer testServer.Close(t)

	conn, err := grpc.NewClient(
		"bufnet",
		grpc.WithContextDialer(feature.BufDialer),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	defer func(conn *grpc.ClientConn) {
		err = conn.Close()
		assert.NoError(t, err)
	}(conn)
	assert.NoError(t, err)

	client := ping.NewPingClient(conn)

	req := &ping.PingRequest{}
	resp, err := client.Ping(context.Background(), req)
	assert.NoError(t, err)
	assert.Equal(t, "pong", resp.GetMessage())
}
