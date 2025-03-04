package main

import (
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/database"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/logger"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server"
)

func main() {
	config.MustConfig()
	database.Connect()
	log := logger.GetLogger()

	err := grpc_server.StartServer()
	if err != nil {
		log.Fatal(err)
		return
	}
}
