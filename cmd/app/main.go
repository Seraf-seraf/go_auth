package main

import (
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server"
)

func main() {
	grpc_server.StartServer()
}
