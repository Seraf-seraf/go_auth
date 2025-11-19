package main

import (
	"context"
	"os/signal"
	"syscall"

	"go.uber.org/zap"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/app"
)

func main() {
	const appCtx = "cmd.app.main"
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	shutdown, err := app.Run(ctx)
	if err != nil {
		zap.L().Fatal(appCtx+": run failed", zap.Error(err))
	}

	<-ctx.Done()
	shutdown()
}
