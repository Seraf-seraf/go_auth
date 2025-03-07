package database

import (
	"fmt"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/logger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type DBClient struct {
	DB *gorm.DB
}

func (c *DBClient) Connect(cfg *config.Config) error {
	log := logger.GetLogger(cfg)

	dsn := fmt.Sprintf(
		"user=%s password=%s dbname=%s host=%s port=%s sslmode=%s",
		cfg.DBUsername, cfg.DBPassword, cfg.DBDatabase, cfg.DBHost, cfg.DBPort, "disable",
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

	log.Println("Успешное подключение к базе данных")

	c.DB = newDB
	return nil
}

func NewDBClient(cfg *config.Config) (*DBClient, error) {
	client := &DBClient{}
	err := client.Connect(cfg)
	if err != nil {
		return nil, err
	}
	return client, nil
}
