package key

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"math/big"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/utils"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/v1/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Service struct {
	jwkRepo    interfaces.JwkRepository
	publicKey  *rsa.PublicKey
	privateKey *rsa.PrivateKey
	lastKid    string
}

func NewKeyService(jwkRepo interfaces.JwkRepository) (*Service, error) {
	s := &Service{
		jwkRepo: jwkRepo,
	}
	if err := s.RotateKeys(context.Background()); err != nil {
		return nil, err
	}

	return s, nil
}

func (s *Service) PublicKey() *rsa.PublicKey {
	return s.publicKey
}

func (s *Service) PrivateKey() *rsa.PrivateKey {
	return s.privateKey
}

func (s *Service) LastKid() string {
	return s.lastKid
}

func (s *Service) RotateKeys(ctx context.Context) error {
	privateKey, publicKey, err := utils.GenerateNewKeys()
	if err != nil {
		return err
	}

	s.privateKey, s.publicKey = privateKey, publicKey

	newJwk, err := s.CreateNewJwk(ctx)
	if err != nil {
		return err
	}

	err = s.jwkRepo.SaveJwk(ctx, newJwk)
	if err != nil {
		return err
	}

	s.lastKid = newJwk.Kid

	return nil
}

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

	if err = s.jwkRepo.SaveJwk(ctx, jwk); err != nil {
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

func (s *Service) GetPublicKeyByKid(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	jwk, err := s.getJwkByKid(ctx, kid)
	if err != nil {
		return nil, err
	}

	return jwt.ParseRSAPublicKeyFromPEM([]byte(jwk.PublicKey))
}

func (s *Service) getJwkByKid(ctx context.Context, kid string) (*auth.JWK, error) {
	set, err := s.GetJwkSet(ctx)
	if err != nil {
		return nil, err
	}

	for _, jwk := range set {
		if jwk.Kid == kid {
			return jwk, nil
		}
	}

	return nil, status.Error(codes.NotFound, "jwk not found")
}
