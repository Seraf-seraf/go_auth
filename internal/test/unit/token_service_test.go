package unit

import (
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token"
	"testing"
)

func TestNewTestTokenService(t *testing.T) {
	service := NewTestTokenService(t)
	assert.IsType(t, &token.Service{}, service)
}
