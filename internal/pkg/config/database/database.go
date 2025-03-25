package database

import (
	"fmt"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type DBClient struct {
	DB *gorm.DB
}

func NewDBClient(cfg *config.Config) (*DBClient, error) {
	client := &DBClient{}
	err := client.connect(cfg)
	if err != nil {
		return nil, err
	}
	return client, nil
}

func (c *DBClient) connect(cfg *config.Config) error {
	dsn := fmt.Sprintf(
		"user=%s password=%s dbname=%s host=%s port=%s sslmode=%s sslkey=%s sslcert=%s",
		cfg.DB.Username,
		cfg.DB.Password,
		cfg.DB.Database,
		cfg.DB.Host,
		cfg.DB.Port,
		cfg.DB.SslMode,
		cfg.DB.ClientPrivateKeyPath,
		cfg.DB.ClientPublicKeyPath,
	)

	newDB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}

	sqlDB, err := newDB.DB()
	if err != nil {
		return err
	}

	if err := sqlDB.Ping(); err != nil {
		return err
	}

	c.DB = newDB
	return nil
}

var ErrGormIsNil = status.Error(codes.Internal, "не инициализирован клиент gorm")
