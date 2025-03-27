package main

import (
	"context"
	"fmt"
	"github.com/sirupsen/logrus"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/database"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/logger"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/redis"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server"
	"google.golang.org/grpc"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.MustLoad()
	log, err := logger.GetLogger(cfg)
	if err != nil {
		log.Fatalf("ошибка инициализации логгера %v", err)
	}

	db, err := database.NewDBClient(cfg)
	if err != nil {
		log.Fatalf("ошибка при подключении к базе данных %v", err)
	}
	defer func(db *database.Client) {
		if err := db.Close(); err != nil {
			log.Fatalf("ошибка при закрытии соединения redis %v", err)
		}
	}(db)
	log.Println("Успешное подключение к базе данных")

	redisClient, err := redis.NewTlsClient(cfg)
	if err != nil {
		log.Fatalf("ошибка подключения к redis: %v", err)
	}
	defer func(RDB *redis.Client) {
		if err := RDB.Close(); err != nil {
			log.Fatalf("ошибка при закрытии соединения redis %v", err)
		}
	}(redisClient)

	log.Println("Успешное подключение к redis")

	addr := fmt.Sprintf(":%s", cfg.App.Port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("ошибка создания сетевого слушателя %v", err)
	}

	server, err := grpc_server.NewServer(cfg, db, log, redisClient)
	if err != nil {
		log.Fatalf("ошибка создания сервера %v", err)
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("gRPC сервер запущен на адресе %s\n", addr)
		if err := server.Serve(lis); err != nil {
			log.Fatalf("Ошибка запуска gRPC сервера: %v", err)
		}
	}()

	<-stop
	gracefulShutdown(log, server)
}

func gracefulShutdown(log logrus.FieldLogger, server *grpc.Server) {
	log.Println("Завершение работы...")

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	stopped := make(chan struct{})
	go func() {
		server.GracefulStop()
		close(stopped)
	}()

	select {
	case <-stopped:
		log.Println("Работа сервера завершена")
	case <-ctx.Done():
		log.Println("Работа сервера завершена принудительно")
	}
}
