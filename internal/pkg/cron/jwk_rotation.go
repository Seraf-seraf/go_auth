package cron

import (
	"context"
	"time"

	"go.uber.org/zap"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/domain/token"
)

func StartJwkRotation(ctx context.Context, d time.Duration, tokenService *token.Service) {
	const appCtx = "cron.StartJwkRotation"
	ticker := time.NewTicker(d)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				zap.L().Info(appCtx + ": ротация ключей")
				_ = tokenService.RotateKeys(ctx)
			case <-ctx.Done():
				zap.L().Info(appCtx + ": остановка ротации ключей")
				return
			}
		}
	}()
}
