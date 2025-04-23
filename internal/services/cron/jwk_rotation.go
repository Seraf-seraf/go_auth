package cron

import (
	"context"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token"
	"log"
	"time"
)

func StartJwkRotation(ctx context.Context, d time.Duration, tokenService *token.Service) {
	ticker := time.NewTicker(d)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				log.Println("Ротация ключей...")
				_ = tokenService.RotateKeys(ctx)
			case <-ctx.Done():
				log.Println("Остановка ротации ключей")
				return
			}
		}
	}()
}
