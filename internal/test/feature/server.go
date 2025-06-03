package feature

import (
	"context"
	"github.com/stretchr/testify/require"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/auth"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/http_server"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/token"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/database"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/grpc_gateway"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/redis"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/manager"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/key"
	token2 "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token/validator"
	mock "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/mocks"
	"net/http/httptest"
	"testing"
	"time"
)

type TestServer struct {
	Server            *httptest.Server
	Cfg               *config.Config
	RepositoryManager *manager.RepositoryManager
	TokenService      *token2.Service
	KeyService        *key.Service
	DatabaseClient    *database.Client
	RedisClient       *redis.Client
	Mailer            *mock.MailerMock
}

func NewTestServer(t *testing.T) *TestServer {
	cfg := &config.Config{
		HttpServer: &http_server.Config{
			Domain:             "localhost.test",
			Host:               "localhost.test",
			Port:               "123456",
			RequestPerMin:      50,
			InsecureSkipVerify: true,
		},
		Token: &token.Config{
			AccessTTL:             15 * time.Minute,
			RefreshTTL:            15 * time.Minute,
			RefreshTokenLimit:     3,
			JwkTTL:                15 * time.Minute,
			ResetPasswordTokenTTL: 15 * time.Minute,
		},
		Auth: &auth.Config{
			MaxAttempts: 20,
		},
	}

	pgContainer := NewTestPostgresContainer(t)
	redisContainer := NewTestRedisContainer(t)

	repoManager, err := manager.NewRepositoryManager(cfg, pgContainer.Client, redisContainer.Client)
	require.NoError(t, err)

	keyService, err := key.NewKeyService(repoManager.JwkRepo)
	require.NoError(t, err)

	tokenValidator, err := validator.NewValidator(
		repoManager.RefreshTokenRepo,
		repoManager.ResetPasswordTokenRepo,
		keyService,
	)
	require.NoError(t, err)

	tokenService, err := token2.NewTokenService(
		repoManager.RefreshTokenRepo,
		repoManager.ResetPasswordTokenRepo,
		keyService,
		tokenValidator,
		cfg,
	)
	require.NoError(t, err)

	mailer := &mock.MailerMock{}

	deps := grpc_gateway.GatewayDependencies{
		Context:       context.Background(),
		Config:        cfg,
		DBClient:      pgContainer.Client,
		RedisClient:   redisContainer.Client,
		RepositoryMgr: repoManager,
		TokenService:  tokenService,
		Mailer:        mailer,
	}

	handler, err := grpc_gateway.NewGatewayHandler(deps)
	require.NoError(t, err)

	server := httptest.NewServer(handler)

	return &TestServer{
		Server:            server,
		Cfg:               cfg,
		RepositoryManager: repoManager,
		TokenService:      tokenService,
		KeyService:        keyService,
		DatabaseClient:    pgContainer.Client,
		RedisClient:       redisContainer.Client,
		Mailer:            mailer,
	}
}
