package feature

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	redis2 "github.com/testcontainers/testcontainers-go/modules/redis"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/redis"
	"testing"
)

func TestNewTestRedisContainer(t *testing.T) {
	container := NewTestRedisContainer(t)
	defer t.Cleanup(func() {
		if err := container.Close(); err != nil {
			require.NoError(t, err)
		}
	})

	client := container.Client

	assert.IsType(t, &redis.Client{}, client)
	assert.IsType(t, &redis2.RedisContainer{}, container.instance)
}
