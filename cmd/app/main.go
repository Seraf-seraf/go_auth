package main

import (
	"context"
	redis2 "github.com/redis/go-redis/v9"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/database"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/logger"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/redis"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.MustLoad()

	log := logger.GetLogger(cfg)
	log.Println("Логгер создан")

	db, err := database.NewDBClient(cfg)
	if err != nil {
		log.Fatalf("ошибка при подключении к базе данных: %v", err)
	}
	log.Println("Успешное подключение к базе данных")

	redisClient, err := redis.NewTlsClient(cfg)
	if err != nil {
		log.Fatalf("ошибка подключения к redis: %v", err)
	}

	defer func(RDB *redis2.Client) {
		err := RDB.Close()
		if err != nil {
			log.Fatalf("ошибка при закрытии соединения redis: %v", err)
		}
	}(redisClient.RDB)

	log.Println("Успешное подключение к redis")

	go func() {
		err = grpc_server.StartServer(cfg, db, log, redisClient)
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
