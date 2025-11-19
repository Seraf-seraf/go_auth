package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/app"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	shutdown, err := app.Run(ctx)
	if err != nil {
		log.Fatal(err)
	}

	<-ctx.Done()
	shutdown()
}
