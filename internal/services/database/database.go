package database

import (
	"fmt"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Client struct {
	DB *gorm.DB
}

func NewClient(cfg *config.Config) (*Client, error) {
	dsn := fmt.Sprintf(
		"user=%s password=%s dbname=%s host=%s port=%s sslmode=%s sslkey=%s sslcert=%s",
		cfg.Database.Username,
		cfg.Database.Password,
		cfg.Database.Database,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.SslMode,
		cfg.Database.ClientPrivateKeyPath,
		cfg.Database.ClientPublicKeyPath,
	)

	newDB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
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
