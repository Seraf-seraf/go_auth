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
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/database"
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

	var newDB *gorm.DB
	{
		// Retry opening the DB until Postgres is fully ready.
		deadline := time.Now().Add(60 * time.Second)
		var lastErr error
		for {
			db, openErr := gorm.Open(postgres2.Open(dsn), &gorm.Config{})
			if openErr == nil {
				newDB = db
				break
			}
			lastErr = openErr
			if time.Now().After(deadline) {
				require.NoError(t, lastErr)
			}
			time.Sleep(500 * time.Millisecond)
		}
	}

	sqlDB, err := newDB.DB()
	require.NoError(t, err)

	// Postgres can accept TCP connections before it's fully ready.
	// Add a short retry loop to wait until Ping succeeds.
	{
		deadline := time.Now().Add(60 * time.Second)
		var lastErr error
		for {
			lastErr = sqlDB.Ping()
			if lastErr == nil {
				break
			}
			if time.Now().After(deadline) {
				require.NoError(t, lastErr)
			}
			time.Sleep(500 * time.Millisecond)
		}
	}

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
