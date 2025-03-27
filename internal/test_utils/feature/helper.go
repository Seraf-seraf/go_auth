package feature

import (
	"context"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"testing"
	"time"
)

func TerminateContainerWithTimeoutCtx(
	timeout time.Duration,
	closure func(ctx context.Context, opts ...testcontainers.TerminateOption) error,
) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	return closure(ctx)
}

func NewTestClientConn(t *testing.T) *grpc.ClientConn {
	clientConn, err := grpc.NewClient(
		"bufnet",
		grpc.WithContextDialer(BufDialer),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)

	return clientConn
}
