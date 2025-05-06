package app

import (
	"context"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/cron"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/database"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/grpc_gateway"
	mailer2 "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/mailer"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/redis"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/manager"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/key"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token/validator"
	"log"
)

type ShutdownFunc func()

func Run(ctx context.Context) (ShutdownFunc, error) {
	cfg := config.MustLoad()
	dbClient, err := database.NewClient(cfg)
	if err != nil {
		return nil, err
	}
	log.Println("Успешное подключение к базе данных")

	redisClient, err := redis.NewTlsClient(cfg)
	if err != nil {
		return nil, err
	}
	log.Println("Успешное подключение к redis")

	repoManager, tokenService, err := createRepoManagerAndTokenService(cfg, dbClient, redisClient)
	if err != nil {
		return nil, err
	}

	go cron.StartJwkRotation(ctx, cfg.Token.JwkTTL, tokenService)

	mailer, err := mailer2.NewMailer()
	if err != nil {
		return nil, err
	}

	deps := grpc_gateway.GatewayDependencies{
		Context:       ctx,
		Config:        cfg,
		DBClient:      dbClient,
		RedisClient:   redisClient,
		RepositoryMgr: repoManager,
		TokenService:  tokenService,
		Mailer:        mailer,
	}

	handler, err := grpc_gateway.NewGatewayHandler(deps)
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
		dbClient.Close()
		redisClient.Close()
	}, nil
}

func createRepoManagerAndTokenService(
	cfg *config.Config,
	db *database.Client,
	redisClient *redis.Client,
) (
	*manager.RepositoryManager,
	*token.Service,
	error,
) {
	repositoryManager, err := manager.NewRepositoryManager(cfg, db, redisClient)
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
