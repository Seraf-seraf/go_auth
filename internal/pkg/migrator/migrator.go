package migrator

import (
	"errors"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jinzhu/gorm"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
)

type AppMigrator struct {
	DB       *gorm.DB
	Config   *config.Config
	migrator *migrate.Migrate
}

func NewMigrator(cfg *config.Config, db *gorm.DB) (*AppMigrator, error) {
	dbName := cfg.DBDatabase

	driver, err := postgres.WithInstance(db.DB(), &postgres.Config{})
	if err != nil {
		return nil, err
	}

	mig, err := migrate.NewWithDatabaseInstance(
		"file://internal/migrations",
		dbName,
		driver,
	)

	if err != nil {
		return nil, err
	}

	return &AppMigrator{
		DB:       db,
		Config:   cfg,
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
	for i := 0; i < n; i++ {
		if err := m.migrator.Steps(-1); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			return err
		}
	}

	return nil
}

func (m *AppMigrator) ForceSetVersionMigration(version int) error {
	return m.migrator.Force(version)
}
