package unit

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/domain/token"
)

func TestNewTestTokenService(t *testing.T) {
	service := NewTestTokenService(t)
	assert.IsType(t, &token.Service{}, service)
}
