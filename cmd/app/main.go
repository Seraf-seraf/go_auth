package main

import (
	"context"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/app"
	log2 "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/log"
	"log"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log2.SetUp()
	defer log2.CloseLogFile()

	shutdown, err := app.Run(ctx)
	if err != nil {
		log.Fatal(err)
	}

	<-ctx.Done()
	shutdown()
}
