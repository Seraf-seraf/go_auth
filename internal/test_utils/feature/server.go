package feature

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"github.com/stretchr/testify/require"
	"gitlab.event-horizon.systems/serafim/gen-go/ping"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	auth2 "gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server/interceptors/auth"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/grpc_server/interceptors/throttle"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/repositories/repository_manager"
	ping2 "gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/ping"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/token"
	"google.golang.org/grpc"
	"google.golang.org/grpc/resolver"
	"google.golang.org/grpc/test/bufconn"
	"net"
	"testing"
	"time"
)

var lis *bufconn.Listener

func init() {
	lis = bufconn.Listen(1024 * 1024)
}

func BufDialer(ctx context.Context, addr string) (net.Conn, error) {
	return lis.Dial()
}

type TestServer struct {
	server                *grpc.Server
	testPostgresContainer *TestPostgresContainer
	testRedisContainer    *TestRedisContainer
}

func NewTestServer(t *testing.T) *TestServer {
	cfg := &config.Config{
		App: &config.AppConfig{
			Env:  "test",
			Host: "localhost_test",
		},
		Request: &config.RequestConfig{
			ReqPerMinute: 50,
		},
		Auth: &config.AuthConfig{
			MaxAttempts:     5,
			LockoutDuration: 5 * time.Minute,
		},
	}

	testPostgresContainer := NewTestPostgresContainer(t)
	dbClient := testPostgresContainer.Client

	testRedisContainer := NewTestRedisContainer(t)
	redisClient := testRedisContainer.Client

	repositoryManager, err := repository_manager.NewRepositoryManager(dbClient, redisClient)
	require.NoError(t, err)

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	publicKey := &privateKey.PublicKey

	tokenService, err := token.NewTokenService(
		cfg,
		repositoryManager.RefreshTokenRepo,
		repositoryManager.ResetPasswordTokenRepo,
		repositoryManager.BlackListTokenRepo,
		privateKey,
		publicKey,
	)
	require.NoError(t, err)

	throttleInterceptor, err := throttle.NewInterceptor(cfg, redisClient)
	require.NoError(t, err)

	authInterceptor, err := auth2.NewInterceptor(cfg, redisClient, tokenService)
	require.NoError(t, err)

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			throttleInterceptor,
			authInterceptor,
		),
	)
	require.IsType(t, &grpc.Server{}, grpcServer)

	return &TestServer{
		server:                grpcServer,
		testPostgresContainer: testPostgresContainer,
		testRedisContainer:    testRedisContainer,
	}
}

func (s *TestServer) Close(t *testing.T) {
	s.testPostgresContainer.Close(t)
	s.testRedisContainer.Close(t)
	s.server.GracefulStop()
}

func (s *TestServer) Serve(t *testing.T) {
	server := s.server
	resolver.SetDefaultScheme("passthrough")
	ping.RegisterPingServer(server, &ping2.HealthCheck{})

	go func() {
		err := server.Serve(lis)
		require.NoError(t, err)
	}()
}
