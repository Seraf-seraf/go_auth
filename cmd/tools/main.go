package main

import (
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/cmd/tools/cli"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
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
