package database

import (
	"fmt"
	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/postgres"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/logger"
)

var DB *gorm.DB

func Connect() *gorm.DB {
	log := logger.GetLogger()

	username := config.Cfg.DBUsername
	password := config.Cfg.DBPassword
	host := config.Cfg.DBHost
	port := config.Cfg.DBPort
	database := config.Cfg.DBDatabase

	dsn := fmt.Sprintf(
		"user=%s password=%s dbname=%s host=%s port=%s sslmode=disable",
		username, password, database, host, port,
	)

	var err error
	DB, err = gorm.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Ошибка подключения к базе данных: %v", err)
	}

	if err := DB.DB().Ping(); err != nil {
		log.Fatalf("Ошибка подключения к базе данных: %v", err)
	}

	log.Println("Успешное подключение к базе данных")

	return DB
}
