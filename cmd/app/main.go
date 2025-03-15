package main

import (
	"context"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/database"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/logger"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/redis"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/migrator"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.MustLoad()
	log := logger.GetLogger(cfg)
	db, err := database.NewDBClient(cfg)
	if err != nil {
		log.Fatalf("ошибка при подключении к базе данных: %v", err)
	}

	rdb, err := redis.NewClient(cfg)
	if err != nil {
		log.Fatalf("ошибка подключения к redis: %v", err)
	}

	m, err := migrator.NewMigrator(cfg, db)
	if err != nil {
		log.Fatalf("ошибка при инициализации мигратора: %v", err)
	}

	_ = m.RunUpMigrations()
	log.Println("Миграции выполнены")

	go func() {
		err = grpc_server.StartServer(cfg, db, log, rdb)
		if err != nil {
			log.Fatal(err)
		}
	}()

	gracefulShutdown(cfg)
}

func gracefulShutdown(cfg *config.Config) {
	log := logger.GetLogger(cfg)

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)

	<-ch
	log.Printf("Завершение работы...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	select {
	case <-ctx.Done():
		log.Println("Работа сервера завершена")
	}
}
