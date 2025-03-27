package feature

import (
	"context"
	"github.com/testcontainers/testcontainers-go"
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
