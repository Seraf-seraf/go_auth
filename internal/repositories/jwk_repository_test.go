package repositories_test

import (
	"context"
	"fmt"
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/feature"
	"gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/v2/gen/auth"
)

type JwkRepositoryTestSuite struct {
	suite.Suite
	testServer *feature.TestServer
}

func TestJwkRepositorySuite(t *testing.T) {
	suite.Run(t, &JwkRepositoryTestSuite{
		testServer: feature.NewTestServer(t),
	})
}

func (s *JwkRepositoryTestSuite) SetupTest() {
	err := s.testServer.RedisClient.Redis.FlushDB(context.Background()).Err()
	require.NoError(s.T(), err)
}

func (s *JwkRepositoryTestSuite) TearDownTest() {
	s.testServer.Server.Close()
}

func (s *JwkRepositoryTestSuite) TestNewJwkRepository() {
	t := s.T()

	repo, err := repositories.NewJwkRepository(s.testServer.Cfg.Token, s.testServer.RedisClient)
	assert.NoError(t, err)

	_, ok := repo.(interfaces.JwkRepository)
	assert.True(t, ok)
}

func (s *JwkRepositoryTestSuite) TestSaveJwk() {
	t := s.T()
	ctx := context.Background()
	repo := s.testServer.RepositoryManager.JwkRepo

	jwk := &auth.JWK{}
	err := repo.SaveJwk(ctx, jwk)
	assert.NoError(t, err)
}

func (s *JwkRepositoryTestSuite) TestGetJwkSet() {
	t := s.T()
	ctx := context.Background()
	repo := s.testServer.RepositoryManager.JwkRepo

	length := rand.Intn(10)
	for i := 0; i < length; i++ {
		jwk := &auth.JWK{
			Kid: fmt.Sprintf("%d", i),
		}
		err := repo.SaveJwk(ctx, jwk)
		assert.NoError(t, err)
	}

	set, err := repo.GetJwkSet(ctx)
	assert.NoError(t, err)
	assert.IsType(t, []*auth.JWK{}, set)
	assert.Len(t, set, length)
}
