package main

import (
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/api_gateway"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/database"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/logger"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/redis"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	cfg := config.MustLoad()
	log, err := logger.GetLogger(cfg)
	if err != nil {
		log.Fatalf("ошибка инициализации логгера %v", err)
	}

	db, err := database.NewClient(cfg)
	if err != nil {
		log.Fatalf("ошибка при подключении к базе данных %v", err)
	}
	defer db.Close()
	log.Println("Успешное подключение к базе данных")

	redisClient, err := redis.NewTlsClient(cfg)
	if err != nil {
		log.Fatalf("ошибка подключения к redis: %v", err)
	}
	defer redisClient.Close()
	log.Println("Успешное подключение к redis")

	if err != nil {
		log.Fatalf("ошибка создания сетевого слушателя %v", err)
	}

	grpcServer, err := grpc_server.NewServer(cfg, db, redisClient)
	if err != nil {
		log.Fatalf("ошибка создания gRPC сервера: %v", err)
	}

	handler, err := api_gateway.NewGatewayHandler(cfg, db, redisClient)
	if err != nil {
		log.Fatalf("ошибка создания HTTP шлюза: %v", err)
	}

	httpServer, err := api_gateway.NewServer(cfg, handler)
	if err != nil {
		log.Fatalf("ошибка создания HTTP сервера: %v", err)
	}

	go grpcServer.Serve(grpcServer.GetListener(), log)
	go httpServer.Serve(httpServer.GetListener(), log)

	<-stop
	grpcServer.Close(log)
}
