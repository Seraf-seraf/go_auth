package cors_test

import (
	cors2 "github.com/rs/cors"
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/grpc_gateway/cors"
	"testing"
)

func TestNewCorsHandler(t *testing.T) {
	c := cors.NewCorsHandler()
	assert.NotNil(t, c)
	assert.IsType(t, &cors2.Cors{}, c)
}
