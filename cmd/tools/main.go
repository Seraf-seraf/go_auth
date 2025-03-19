package main

import (
	"gitlab.event-horizon.systems/serafim/ritm-sso/cmd/tools/cli"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"log"
)

func main() {
	cfg := config.MustLoad()

	rootCmd := cli.NewRootCmd()
	rootCmd.AddCommand(cli.NewMigrateCmd(cfg))

	if err := rootCmd.Execute(); err != nil {
		log.Fatalf("CLI error: %v", err)
	}
}
