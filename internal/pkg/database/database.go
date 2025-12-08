package database

import (
	"fmt"
	"time"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	log2 "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/log"
	pkgerrors "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/errors"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Client struct {
	DB *gorm.DB
}

func NewClient(cfg *config.Config) (*Client, error) {
	dsn := fmt.Sprintf(
		"user=%s password=%s dbname=%s host=%s port=%s sslmode=disable",
		cfg.Database.Username,
		cfg.Database.Password,
		cfg.Database.Database,
		cfg.Database.Host,
		cfg.Database.Port,
	)

	newLogger := logger.New(
		log2.SetUp(cfg.Logger),
		logger.Config{
			SlowThreshold:             5 * time.Second,
			LogLevel:                  logger.Info,
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
			ParameterizedQueries:      true,
		},
	)

	newDB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger:                                   newLogger,
		PrepareStmt:                              true,
		DisableForeignKeyConstraintWhenMigrating: true,
		IgnoreRelationshipsWhenMigrating:         true,
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := newDB.DB()
	if err != nil {
		return nil, err
	}

	if err = sqlDB.Ping(); err != nil {
		return nil, err
	}

	return &Client{
		DB: newDB,
	}, nil
}

func (db *Client) Close() error {
	sqlDB, err := db.DB.DB()
	if err != nil {
		return err
	}

	return sqlDB.Close()
}

var ErrGormIsNil = pkgerrors.NewInternalError("не инициализирован клиент gorm")
