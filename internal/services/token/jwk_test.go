package token_test

import (
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/unit"
	"gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/auth"
	"testing"
)

func TestGenerateJWKSet(t *testing.T) {
	s := unit.NewTestTokenService(t)

	jwkSet, err := s.GenerateJwkSet()
	jwk := jwkSet[0]

	assert.NoError(t, err, "Ошибка получения jwk")
	assert.IsType(t, []*auth.JWK{}, jwkSet)
	assert.NotNil(t, jwk.PublicKey)
	assert.Equal(t, "RSA", jwk.Kty)
	assert.Equal(t, "RS256", jwk.Alg)
}
