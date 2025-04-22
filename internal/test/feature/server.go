package feature

import (
	"github.com/stretchr/testify/require"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/auth"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/http_server"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/jwt"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/api_gateway"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/utils"
	"net/http/httptest"
	"testing"
)

func NewTestSerer(t *testing.T) *httptest.Server {
	cfg := &config.Config{
		HttpServer: &http_server.Config{
			Host:               "localhost.test",
			Port:               "123456",
			RequestPerMin:      50,
			PrivateKeyPath:     utils.GetPathFromProjectRoot("internal/test/testdata/key.test"),
			PublicKeyPath:      utils.GetPathFromProjectRoot("internal/test/testdata/crt.test"),
			InsecureSkipVerify: true,
		},
		Jwt: &jwt.Config{
			PrivateKeyPath: utils.GetPathFromProjectRoot("internal/test/testdata/key.test"),
			PublicKeyPath:  utils.GetPathFromProjectRoot("internal/test/testdata/crt.test"),
		},
		Auth: &auth.Config{
			MaxAttempts: 20,
		},
	}

	pg := NewTestPostgresContainer(t)
	redis := NewTestRedisContainer(t)

	handler, err := api_gateway.NewGatewayHandler(cfg, pg.Client, redis.Client)
	require.NoError(t, err)

	server := httptest.NewServer(handler)

	return server
}
