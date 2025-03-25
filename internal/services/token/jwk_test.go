package token

import (
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/test_utils"
	"math/big"
	"testing"
)

func TestGenerateJWK(t *testing.T) {
	s := test_utils.NewTestTokenService()

	n := base64.RawURLEncoding.EncodeToString(s.publicKey.N.Bytes())
	e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(s.publicKey.E)).Bytes())

	pubASN1, err := x509.MarshalPKIXPublicKey(s.publicKey)
	if err != nil {
		panic("ошибка при маршалинге публичного ключа")
	}
	pubKey := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubASN1})

	jwk, err := s.GenerateJWK()

	assert.NoError(t, err, "Ошибка получения jwk")
	assert.IsType(t, &JWK{}, jwk)
	assert.Equal(t, jwk.Kty, "RSA")
	assert.Equal(t, jwk.N, n)
	assert.Equal(t, jwk.E, e)
	assert.Equal(t, jwk.Alg, "RS256")
	assert.Equal(t, jwk.Kid, s.cfg.App.Host)
	assert.Equal(t, jwk.PublicKey, string(pubKey))
}
