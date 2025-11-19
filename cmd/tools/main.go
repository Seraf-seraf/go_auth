package main

import (
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/cmd/tools/cli"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"go.uber.org/zap"
)

func main() {
	const appCtx = "cmd.tools.main"
	cfg := config.MustLoad()

	rootCmd := cli.NewRootCmd()
	rootCmd.AddCommand(cli.NewMigrateCmd(cfg))

	if err := rootCmd.Execute(); err != nil {
		zap.L().Fatal(appCtx+": cli error", zap.Error(err))
	}
}
