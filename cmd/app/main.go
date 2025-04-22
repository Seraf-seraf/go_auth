package main

import (
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	log2 "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/log"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/api_gateway"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/database"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/redis"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	log2.SetUp()
	defer log2.CloseLogFile()

	cfg := config.MustLoad()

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

	handler, err := api_gateway.NewGatewayHandler(cfg, db, redisClient)
	if err != nil {
		log.Fatalf("ошибка создания HTTP шлюза: %v", err)
	}

	httpServer, err := api_gateway.NewServer(cfg, handler)
	if err != nil {
		log.Fatalf("ошибка создания HTTP сервера: %v", err)
	}
	defer httpServer.Shutdown()

	go httpServer.Serve(httpServer.GetListener())

	<-stop
}
