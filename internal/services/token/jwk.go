package token

import (
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"math/big"
)

const (
	AppKid = "ritm_sso_service"
)

type JWK struct {
	Kty       string `json:"kty"`
	N         string `json:"n"`
	E         string `json:"e"`
	Alg       string `json:"alg"`
	Kid       string `json:"kid"`
	PublicKey string `json:"public_key"`
}

func (s *Service) GenerateJWK() (*JWK, error) {
	n := base64.RawURLEncoding.EncodeToString(s.publicKey.N.Bytes())
	e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(s.publicKey.E)).Bytes())

	pubASN1, err := x509.MarshalPKIXPublicKey(s.publicKey)
	if err != nil {
		return nil, fmt.Errorf("ошибка при маршалинге публичного ключа: %w", err)
	}
	pubPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubASN1})

	jwk := &JWK{
		Kty:       "RSA",
		N:         n,
		E:         e,
		Alg:       "RS256",
		Kid:       AppKid,
		PublicKey: string(pubPEM),
	}

	return jwk, nil
}
