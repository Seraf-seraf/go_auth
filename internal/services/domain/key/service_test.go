package key_test

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/feature"
	"gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/v1/auth"
)

type KeyServiceTestSuite struct {
	suite.Suite
	testServer *feature.TestServer
}

func TestKeyServiceTestSuite(t *testing.T) {
	suite.Run(t, &KeyServiceTestSuite{
		testServer: feature.NewTestServer(t),
	})
}

func (s *KeyServiceTestSuite) TearDownSuite() {
	s.testServer.Server.Close()
}

func (s *KeyServiceTestSuite) TestPublicKey() {
	t := s.T()
	t.Parallel()

	service := s.testServer.KeyService
	assert.NotNil(t, service.PublicKey())
}

func (s *KeyServiceTestSuite) TestPrivateKey() {
	t := s.T()
	t.Parallel()

	service := s.testServer.KeyService
	assert.NotNil(t, service.PrivateKey())
}

func (s *KeyServiceTestSuite) TestLastKid() {
	t := s.T()
	t.Parallel()

	service := s.testServer.KeyService
	assert.NotNil(t, service.LastKid())
}

func (s *KeyServiceTestSuite) TestCreateNewJwk() {
	t := s.T()
	t.Parallel()
	service := s.testServer.KeyService

	jwk, err := service.CreateNewJwk(context.Background())
	assert.NoError(t, err)
	assert.IsType(t, &auth.JWK{}, jwk)
}

func (s *KeyServiceTestSuite) TestGetJwkSet() {
	t := s.T()
	t.Parallel()
	service := s.testServer.KeyService

	set, err := service.GetJwkSet(context.Background())
	assert.NoError(t, err)
	assert.IsType(t, []*auth.JWK{}, set)
}

func (s *KeyServiceTestSuite) TestGetPublicKeyByKid() {
	t := s.T()
	service := s.testServer.KeyService
	ctx := context.Background()

	jwk, _ := service.CreateNewJwk(ctx)
	publicKey, err := service.GetPublicKeyByKid(ctx, jwk.Kid)
	assert.NoError(t, err)

	pubASN1, err := x509.MarshalPKIXPublicKey(publicKey)
	assert.NoError(t, err)

	pubPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubASN1,
	})

	publicKeyStr := string(pubPEM)
	assert.Equal(t, jwk.PublicKey, publicKeyStr)
}

func (s *KeyServiceTestSuite) TestGetPublicKeyByKid_whenPublicKeyNotFound() {
	t := s.T()
	t.Parallel()
	service := s.testServer.KeyService
	ctx := context.Background()

	_, err := service.GetPublicKeyByKid(ctx, "kid")
	assert.Error(t, err)
	assert.EqualError(t, err, "rpc error: code = NotFound desc = jwk not found")
}
