package feature

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/docker/go-connections/nat"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/database"
	postgres2 "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type TestPostgresContainer struct {
	instance *postgres.PostgresContainer
	Client   *database.Client
}

func NewTestPostgresContainer(t *testing.T) *TestPostgresContainer {
	t.Helper()

	const (
		postgresImage = "postgres:17-alpine"
		dbName        = "test"
		dbUser        = "postgres"
		dbPassword    = "postgres"
		dbPort        = "5432/tcp"
	)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	postgresContainer, err := postgres.Run(ctx,
		postgresImage,
		postgres.WithDatabase(dbName),
		postgres.WithUsername(dbUser),
		postgres.WithPassword(dbPassword),
		testcontainers.WithWaitStrategy(wait.ForAll(
			wait.ForListeningPort(dbPort),
			wait.ForSQL(dbPort, "postgres", func(host string, port nat.Port) string {
				return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", dbUser, dbPassword, host, port.Port(), dbName)
			}).WithStartupTimeout(time.Minute),
		)),
	)
	require.NoError(t, err)

	dsn, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	newDB, err := gorm.Open(postgres2.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	sqlDB, err := newDB.DB()
	require.NoError(t, err)

	require.NoError(t, sqlDB.Ping())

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
