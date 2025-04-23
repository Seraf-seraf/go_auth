package token

import (
	"context"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"github.com/google/uuid"
	"gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/auth"
	"math/big"
)

func (s *Service) CreateNewJwk(ctx context.Context) (*auth.JWK, error) {
	n := base64.RawURLEncoding.EncodeToString(s.publicKey.N.Bytes())
	e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(s.publicKey.E)).Bytes())
	kid, err := uuid.NewUUID()
	if err != nil {
		return nil, err
	}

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
		Kid:       kid.String(),
		PublicKey: string(pubKey),
	}

	if err := s.jwkRepo.SaveJwk(ctx, jwk); err != nil {
		return nil, err
	}

	return jwk, nil
}

func (s *Service) GetJwkSet(ctx context.Context) ([]*auth.JWK, error) {
	set, err := s.jwkRepo.GetJwkSet(ctx)
	if err != nil {
		return nil, err
	}
	return set, nil
}
