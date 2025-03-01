package main

import (
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/database"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/logger"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server"
)

func main() {
	config.LoadConfig()
	database.Connect()
	logger.GetLogger()

	grpc_server.StartServer()
}
