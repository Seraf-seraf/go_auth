package app

import (
	"context"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	log2 "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/log"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/cron"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/database"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/grpc_gateway"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/redis"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/manager"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/key"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/passwordhistory"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token/validator"
	"go.uber.org/zap"
)

type ShutdownFunc func()

func Run(ctx context.Context) (ShutdownFunc, error) {
	const appCtx = "app.Run"
	cfg := config.MustLoad()
	log2.Init(cfg.Logger)

	dbClient, err := database.NewClient(cfg)
	if err != nil {
		return nil, err
	}
	zap.L().Info(appCtx + ": успешно подключились к базе данных")

	redisClient, err := redis.NewClient(cfg)
	if err != nil {
		return nil, err
	}
	zap.L().Info(appCtx + ": успешно подключились к redis")

	repoManager, tokenService, passwordHistoryService, err := createRepoManagerAndServices(cfg, dbClient, redisClient)
	if err != nil {
		return nil, err
	}

	go cron.StartJwkRotation(ctx, cfg.Token.JwkTTL, tokenService)

	deps := grpc_gateway.GatewayDependencies{
		Context:                ctx,
		Config:                 cfg,
		DBClient:               dbClient,
		RedisClient:            redisClient,
		RepositoryMgr:          repoManager,
		TokenService:           tokenService,
		PasswordHistoryService: passwordHistoryService,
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

func createRepoManagerAndServices(
	cfg *config.Config,
	db *database.Client,
	redisClient *redis.Client,
) (
	*manager.RepositoryManager,
	*token.Service,
	*passwordhistory.Service,
	error,
) {
	repositoryManager, err := manager.NewRepositoryManager(cfg, db, redisClient)
	if err != nil {
		return nil, nil, nil, err
	}

	keyService, err := key.NewKeyService(repositoryManager.JwkRepo)
	if err != nil {
		return nil, nil, nil, err
	}

	tokenValidator, err := validator.NewValidator(
		repositoryManager.RefreshTokenRepo,
		keyService,
	)
	if err != nil {
		return nil, nil, nil, err
	}

	tokenService, err := token.NewTokenService(
		repositoryManager.RefreshTokenRepo,
		keyService,
		tokenValidator,
		cfg,
	)
	if err != nil {
		return nil, nil, nil, err
	}

	zap.L().Info("auth config loaded",
		zap.Duration("min_password_age", cfg.Auth.MinPasswordAge),
		zap.Duration("max_password_age", cfg.Auth.MaxPasswordAge),
	)

	passwordHistoryService, err := passwordhistory.NewService(
		repositoryManager.PasswordHistoryRepo,
		cfg.Auth.PasswordHistoryLimit,
		cfg.Auth.MaxPasswordAge,
	)
	if err != nil {
		return nil, nil, nil, err
	}

	return repositoryManager, tokenService, passwordHistoryService, nil
}
