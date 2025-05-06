package feature

import (
	"github.com/stretchr/testify/require"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/auth"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/http_server"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/token"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/database"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/grpc_gateway"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/redis"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/utils"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/manager"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/key"
	token2 "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token/validator"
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
}

func NewTestServer(t *testing.T) *TestServer {
	privateKeyPath, err := utils.GetPathFromProjectRoot("internal/test/testdata/key.test")
	require.NoError(t, err)

	publicKeyPath, err := utils.GetPathFromProjectRoot("internal/test/testdata/crt.test")
	require.NoError(t, err)

	cfg := &config.Config{
		HttpServer: &http_server.Config{
			Host:               "localhost.test",
			Port:               "123456",
			RequestPerMin:      50,
			PrivateKeyPath:     privateKeyPath,
			PublicKeyPath:      publicKeyPath,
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

	pg := NewTestPostgresContainer(t)
	redisContainer := NewTestRedisContainer(t)

	repositoryManager, err := manager.NewRepositoryManager(cfg, pg.Client, redisContainer.Client)
	require.NoError(t, err)

	keyService, err := key.NewKeyService(repositoryManager.JwkRepo)
	require.NoError(t, err)

	tokenValidator, err := validator.NewValidator(
		repositoryManager.RefreshTokenRepo,
		repositoryManager.ResetPasswordTokenRepo,
		keyService,
	)
	require.NoError(t, err)

	tokenService, err := token2.NewTokenService(
		repositoryManager.RefreshTokenRepo,
		repositoryManager.ResetPasswordTokenRepo,
		keyService,
		tokenValidator,
		cfg,
	)
	require.NoError(t, err)

	handler, err := grpc_gateway.NewGatewayHandler(cfg, redisContainer.Client, repositoryManager, tokenService)
	require.NoError(t, err)

	server := httptest.NewServer(handler)

	return &TestServer{
		Server:            server,
		Cfg:               cfg,
		RepositoryManager: repositoryManager,
		TokenService:      tokenService,
		KeyService:        keyService,
		DatabaseClient:    pg.Client,
		RedisClient:       redisContainer.Client,
	}
}
