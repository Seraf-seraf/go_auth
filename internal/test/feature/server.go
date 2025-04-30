package feature

import (
	"github.com/stretchr/testify/require"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/auth"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/http_server"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/token"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/grpc_gateway"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/utils"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/manager/repository_manager"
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
	RepositoryManager *repository_manager.RepositoryManager
	TokenService      *token2.Service
}

func NewTestServer(t *testing.T) *TestServer {
	cfg := &config.Config{
		HttpServer: &http_server.Config{
			Host:               "localhost.test",
			Port:               "123456",
			RequestPerMin:      50,
			PrivateKeyPath:     utils.GetPathFromProjectRoot("internal/test/testdata/key.test"),
			PublicKeyPath:      utils.GetPathFromProjectRoot("internal/test/testdata/crt.test"),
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
	redis := NewTestRedisContainer(t)

	repositoryManager, err := repository_manager.NewRepositoryManager(cfg, pg.Client, redis.Client)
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

	handler, err := grpc_gateway.NewGatewayHandler(cfg, redis.Client, repositoryManager, tokenService)
	require.NoError(t, err)

	server := httptest.NewServer(handler)

	return &TestServer{
		Server:            server,
		Cfg:               cfg,
		RepositoryManager: repositoryManager,
		TokenService:      tokenService,
	}
}
