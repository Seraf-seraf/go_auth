package main

import (
	"context"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/database"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/logger"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/migrator"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.MustLoad()
	log := logger.GetLogger()
	db := database.Connect()

	m, err := migrator.NewMigrator(cfg, db)
	if err != nil {
		log.Fatalf("ошибка при инициализации мигратора: %v", err)
	}

	err = m.RunUpMigrations()
	if err != nil {
		log.Fatal(err)
	}

	go func() {
		err = grpc_server.StartServer()
		if err != nil {
			log.Fatal(err)
		}
	}()

	gracefulShutdown()
}

func gracefulShutdown() {
	log := logger.GetLogger()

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
