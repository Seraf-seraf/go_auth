package feature

import (
	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/database"
	"testing"
)

func TestNewTestPostgresContainer(t *testing.T) {
	container := NewTestPostgresContainer(t)
	defer container.Close(t)

	client := container.Client
	assert.IsType(t, &database.Client{}, client)
	assert.IsType(t, &postgres.PostgresContainer{}, container.instance)
}
