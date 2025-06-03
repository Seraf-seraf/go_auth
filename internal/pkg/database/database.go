package database

import (
	"fmt"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	log2 "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"time"
)

type Client struct {
	DB *gorm.DB
}

func NewClient(cfg *config.Config) (*Client, error) {
	dsn := fmt.Sprintf(
		"user=%s password=%s dbname=%s host=%s port=%s sslmode=%s",
		cfg.Database.Username,
		cfg.Database.Password,
		cfg.Database.Database,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.SslMode,
	)

	if cfg.Database.ClientPrivateKeyPath != "" && cfg.Database.ClientPublicKeyPath != "" {
		dsn += fmt.Sprintf(
			" sslkey=%s sslcert=%s",
			cfg.Database.ClientPrivateKeyPath,
			cfg.Database.ClientPublicKeyPath,
		)
	}

	newLogger := logger.New(
		log2.SetUp(),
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

var ErrGormIsNil = status.Error(codes.Internal, "не инициализирован клиент gorm")
