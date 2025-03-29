package main

import (
	"fmt"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/api_gateway"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/database"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/logger"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/redis"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cfg := config.MustLoad()
	log, err := logger.GetLogger(cfg)
	if err != nil {
		log.Fatalf("ошибка инициализации логгера %v", err)
	}

	db, err := database.NewClient(cfg)
	if err != nil {
		log.Fatalf("ошибка при подключении к базе данных %v", err)
	}
	defer func(db *database.Client) {
		if err := db.Close(); err != nil {
			log.Fatalf("ошибка при закрытии соединения с базой данных %v", err)
		}
	}(db)
	log.Println("Успешное подключение к базе данных")

	redisClient, err := redis.NewTlsClient(cfg)
	if err != nil {
		log.Fatalf("ошибка подключения к redis: %v", err)
	}
	defer func(client *redis.Client) {
		if err := client.Close(); err != nil {
			log.Fatalf("ошибка при закрытии соединения с redis %v", err)
		}
	}(redisClient)
	log.Println("Успешное подключение к redis")

	addr := fmt.Sprintf("%s:%s", cfg.GrpcServer.Host, cfg.GrpcServer.Port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("ошибка создания сетевого слушателя %v", err)
	}

	grpcServer, err := grpc_server.NewServer(cfg, db, redisClient)
	if err != nil {
		log.Fatalf("ошибка создания gRPC сервера: %v", err)
	}

	mux, err := api_gateway.NewGatewayServer(cfg, db, redisClient)
	if err != nil {
		log.Fatalf("ошибка создания HTTP шлюза: %v", err)
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go grpcServer.Serve(lis, log)

	httpAddr := fmt.Sprintf("%s:%s", cfg.GrpcServer.Host, cfg.HttpServer.Port)

	go func() {
		log.Printf("HTTP шлюз запущен на %s", httpAddr)
		if err = http.ListenAndServeTLS(httpAddr, cfg.HttpServer.PublicKeyPath, cfg.HttpServer.PrivateKeyPath, mux); err != nil {
			log.Fatalf("Ошибка запуска HTTP шлюза: %v", err)
		}
	}()

	<-stop
	grpcServer.Close(log)
}
