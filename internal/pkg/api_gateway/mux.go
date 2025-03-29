package api_gateway

import (
	"context"
	"crypto/tls"
	"fmt"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/credentials"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/repositories/manager/repository_manager"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/auth"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/database"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/ping"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/redis"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/token"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/utils"
	a "gitlab.event-horizon.systems/serafim/sso_grpc_definitions/gen/auth"
	p "gitlab.event-horizon.systems/serafim/sso_grpc_definitions/gen/ping"
	"google.golang.org/grpc"
)

func NewGatewayServer(
	cfg *config.Config,
	db *database.Client,
	redisClient *redis.Client,
) (*runtime.ServeMux, error) {
	ctx := context.Background()

	repositoryManager, err := repository_manager.NewRepositoryManager(db, redisClient)
	if err != nil {
		return nil, err
	}

	privateKey, publicKey, err := utils.ParsePemKeys(cfg.Jwt.PrivateKeyPath, cfg.Jwt.PublicKeyPath)
	if err != nil {
		return nil, err
	}

	tokenService, err := token.NewTokenService(
		cfg,
		repositoryManager.RefreshTokenRepo,
		repositoryManager.ResetPasswordTokenRepo,
		repositoryManager.BlackListTokenRepo,
		privateKey,
		publicKey,
	)

	creds, err := credentials.NewCredentials(cfg.ApiGateway.PublicKeyPath, cfg.ApiGateway.PrivateKeyPath, tls.NoClientCert, true)
	if err != nil {
		return nil, err
	}

	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(creds),
	}

	mux := runtime.NewServeMux()
	err = a.RegisterAuthHandlerServer(ctx, mux, auth.NewService(tokenService, repositoryManager.UserRepo))
	if err != nil {
		return nil, err
	}

	err = p.RegisterPingHandlerServer(ctx, mux, &ping.Service{})
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("%s:%s", cfg.GrpcServer.Host, cfg.GrpcServer.Port)

	err = a.RegisterAuthHandlerFromEndpoint(ctx, mux, endpoint, opts)
	if err != nil {
		return nil, err
	}

	err = p.RegisterPingHandlerFromEndpoint(ctx, mux, endpoint, opts)

	return mux, nil
}
