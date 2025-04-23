package feature

import (
	"context"
	"errors"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/database"
	postgres2 "gorm.io/driver/postgres"
	"gorm.io/gorm"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type TestPostgresContainer struct {
	instance *postgres.PostgresContainer
	Client   *database.Client
}

func NewTestPostgresContainer(t *testing.T) *TestPostgresContainer {
	ctx := context.Background()

	postgresContainer, err := postgres.Run(ctx,
		"postgres:latest",
		postgres.WithDatabase("test"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(wait.ForListeningPort("5432/tcp")),
	)
	require.NoError(t, err)

	dsn, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	newDB, err := gorm.Open(postgres2.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	sqlDB, err := newDB.DB()
	require.NoError(t, err)

	err = sqlDB.Ping()
	require.NoError(t, err)

	m, err := migrate.New(
		getMigrationsPath(),
		dsn,
	)
	require.NoError(t, err)

	err = m.Up()
	require.True(t, err == nil || errors.Is(err, migrate.ErrNoChange))

	return &TestPostgresContainer{
		instance: postgresContainer,
		Client: &database.Client{
			DB: newDB,
		},
	}
}

func (c *TestPostgresContainer) Close(t *testing.T) {
	require.NoError(t, c.Client.Close())
	require.NoError(t, TerminateContainerWithTimeoutCtx(time.Minute, c.instance.Terminate))
}

func getMigrationsPath() string {
	_, b, _, _ := runtime.Caller(0)
	basePath := filepath.Dir(b)
	return "file://" + filepath.Join(basePath, "../../../internal/database/migrations")
}
