package token

import (
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/auth"
	"math/big"
	"time"
)

type JwkMeta struct {
	Jwk       *auth.JWK
	CreatedAt time.Time
	ExpiresAt time.Time
	IsActive  bool
}

func (s *Service) GenerateJwkSet() ([]*auth.JWK, error) {
	n := base64.RawURLEncoding.EncodeToString(s.publicKey.N.Bytes())
	e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(s.publicKey.E)).Bytes())

	pubASN1, err := x509.MarshalPKIXPublicKey(s.publicKey)
	if err != nil {
		return nil, err
	}
	pubKey := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubASN1})

	jwk := &auth.JWK{
		Kty:       "RSA",
		N:         n,
		E:         e,
		Alg:       "RS256",
		Kid:       s.cfg.HttpServer.Host,
		PublicKey: string(pubKey),
	}

	return []*auth.JWK{jwk}, nil
}
