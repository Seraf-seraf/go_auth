package token_test

import (
	"testing"

	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/unit"
)

func TestNewClientAccessToken(t *testing.T) {
	s := unit.NewTestTokenService(t)
	client := &models.SystemClient{ClientID: "svc", Scopes: pq.StringArray{"tokens.issue"}}

	tokenValue, ttl, err := s.NewClientAccessToken(client)

	require.NoError(t, err)
	require.NotEmpty(t, tokenValue)
	require.True(t, ttl > 0)
}
