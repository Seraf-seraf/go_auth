package migrator

import (
	"errors"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/database"
)

type AppMigrator struct {
	dbClient *database.Client
	cfg      *config.Config
	migrator *migrate.Migrate
}

func NewMigrator(cfg *config.Config) (*AppMigrator, error) {
	dbClient, err := database.NewClient(cfg)
	if err != nil {
		return nil, err
	}

	db, err := dbClient.DB.DB()
	if err != nil {
		return nil, err
	}

	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return nil, err
	}

	mig, err := migrate.NewWithDatabaseInstance(
		"file://internal/database/migrations",
		cfg.Database.Database,
		driver,
	)
	if err != nil {
		return nil, err
	}

	return &AppMigrator{
		dbClient: dbClient,
		cfg:      cfg,
		migrator: mig,
	}, nil
}

func (m *AppMigrator) RunUpMigrations() error {
	if err := m.migrator.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}

func (m *AppMigrator) RunDownMigrations() error {
	if err := m.migrator.Down(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}

func (m *AppMigrator) RunDownNMigrations(n int) error {
	if err := m.migrator.Steps(-n); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}

func (m *AppMigrator) ForceSetVersionMigration(version int) error {
	return m.migrator.Force(version)
}
