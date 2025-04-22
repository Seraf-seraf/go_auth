package feature

import (
	"context"
	redis3 "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go/modules/redis"
	redis2 "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/redis"
	"net/url"
	"testing"
	"time"
)

type TestRedisContainer struct {
	instance *redis.RedisContainer
	Client   *redis2.Client
}

func NewTestRedisContainer(t *testing.T) *TestRedisContainer {
	ctx := context.Background()

	redisContainer, err := redis.Run(ctx, "redis:latest")
	require.NoError(t, err)

	addr, err := redisContainer.ConnectionString(ctx)
	require.NoError(t, err)

	u, err := url.Parse(addr)
	require.NoError(t, err)

	client := redis3.NewClient(&redis3.Options{
		Addr: u.Host,
	})
	err = client.Ping(ctx).Err()
	require.NoError(t, err)

	return &TestRedisContainer{
		instance: redisContainer,
		Client: &redis2.Client{
			Redis: client,
		},
	}
}

func (c *TestRedisContainer) Close(t *testing.T) {
	require.NoError(t, c.Client.Close())
	require.NoError(t, TerminateContainerWithTimeoutCtx(time.Minute, c.instance.Terminate))
}
