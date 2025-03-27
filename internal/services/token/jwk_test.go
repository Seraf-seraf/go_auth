package token_test

import (
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/token"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/test_utils/unit"
	"testing"
)

func TestGenerateJWK(t *testing.T) {
	s := unit.NewTestTokenService(t)

	jwk, err := s.GenerateJWK()

	assert.NoError(t, err, "Ошибка получения jwk")
	assert.IsType(t, &token.JWK{}, jwk)
	assert.NotNil(t, jwk.PublicKey)
	assert.Equal(t, "RSA", jwk.Kty)
	assert.Equal(t, "RS256", jwk.Alg)
}
