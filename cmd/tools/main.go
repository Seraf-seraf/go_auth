package main

import (
	"gitlab.event-horizon.systems/serafim/ritm-sso/cmd/tools/cli"
	"log"
)

func main() {
	rootCmd := cli.NewRootCmd()
	rootCmd.AddCommand(cli.NewMigrateCmd())

	if err := rootCmd.Execute(); err != nil {
		log.Fatalf("CLI error: %v", err)
	}
}
