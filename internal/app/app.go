package app

import (
	"context"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/cron"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/database"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/grpc_gateway"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/redis"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/manager/repository_manager"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/key"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token/validator"
	"log"
)

type ShutdownFunc func()

func Run(ctx context.Context) (ShutdownFunc, error) {
	cfg := config.MustLoad()
	db, err := database.NewClient(cfg)
	if err != nil {
		return nil, err
	}
	log.Println("Успешное подключение к базе данных")

	redisClient, err := redis.NewTlsClient(cfg)
	if err != nil {
		return nil, err
	}
	log.Println("Успешное подключение к redis")

	repoManager, tokenService, err := createRepoManagerAndTokenService(cfg, db, redisClient)
	if err != nil {
		return nil, err
	}

	go cron.StartJwkRotation(ctx, cfg.Token.JwkTTL, tokenService)

	handler, err := grpc_gateway.NewGatewayHandler(cfg, redisClient, repoManager, tokenService)
	if err != nil {
		return nil, err
	}

	httpServer, err := grpc_gateway.NewServer(cfg, handler)
	if err != nil {
		return nil, err
	}

	go httpServer.Serve(httpServer.GetListener())

	return func() {
		httpServer.Shutdown()
		db.Close()
		redisClient.Close()
	}, nil
}

func createRepoManagerAndTokenService(
	cfg *config.Config,
	db *database.Client,
	redisClient *redis.Client,
) (
	*repository_manager.RepositoryManager,
	*token.Service,
	error,
) {
	repositoryManager, err := repository_manager.NewRepositoryManager(cfg, db, redisClient)
	if err != nil {
		return nil, nil, err
	}

	keyService, err := key.NewKeyService(repositoryManager.JwkRepo)
	if err != nil {
		return nil, nil, err
	}

	tokenValidator, err := validator.NewValidator(
		repositoryManager.RefreshTokenRepo,
		repositoryManager.ResetPasswordTokenRepo,
		keyService,
	)
	if err != nil {
		return nil, nil, err
	}

	tokenService, err := token.NewTokenService(
		repositoryManager.RefreshTokenRepo,
		repositoryManager.ResetPasswordTokenRepo,
		keyService,
		tokenValidator,
		cfg,
	)
	if err != nil {
		return nil, nil, err
	}

	return repositoryManager, tokenService, nil
}
