package feature_test

import (
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/feature"
	"testing"
)

func TestNewTestSerer(t *testing.T) {
	testServer := feature.NewTestSerer(t)
	assert.NotNil(t, testServer)
}
