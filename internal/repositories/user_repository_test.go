package repositories_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/feature"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type UserRepositoryTestSuite struct {
	suite.Suite
	userRepo          interfaces.UserRepository
	postgresContainer *feature.TestPostgresContainer
}

func TestRepositoryTestSuite(t *testing.T) {
	suite.Run(t, &UserRepositoryTestSuite{})
}

func (s *UserRepositoryTestSuite) SetupSuite() {
	t := s.T()
	s.postgresContainer = feature.NewTestPostgresContainer(t)

	repo, err := repositories.NewUserRepository(s.postgresContainer.Client.DB)
	require.NoError(t, err)

	s.userRepo = repo
}

func (s *UserRepositoryTestSuite) SetupTest() {
	t := s.T()
	err := s.postgresContainer.Client.DB.Exec("TRUNCATE TABLE users RESTART IDENTITY CASCADE").Error
	require.NoError(t, err)
}

func (s *UserRepositoryTestSuite) TearDownSuite() {
	s.postgresContainer.Close(s.T())
}

func (s *UserRepositoryTestSuite) TestNewUserRepository_whenGormIsNil() {
	t := s.T()

	repo, err := repositories.NewUserRepository(nil)
	assert.Error(t, err)
	assert.Nil(t, repo)
}

func (s *UserRepositoryTestSuite) TestFindByEmail() {
	t := s.T()
	ctx := context.Background()
	someUser := &models.User{
		Model: gorm.Model{
			ID: 1,
		},
		Email: "user@example.com",
	}

	user, err := s.userRepo.CreateUser(ctx, someUser)
	assert.NoError(t, err)

	res, err := s.userRepo.FindByEmail(ctx, user.Email)
	assert.NoError(t, err)
	assert.Equal(t, someUser.ID, res.ID)
	assert.Equal(t, someUser.Email, res.Email)
}

func (s *UserRepositoryTestSuite) TestFindByEmail_whenNotFound() {
	t := s.T()
	ctx := context.Background()

	res, err := s.userRepo.FindByEmail(ctx, "notfound@example.com")
	st, _ := status.FromError(err)

	assert.Equal(t, codes.NotFound, st.Code())
	assert.Error(t, err)
	assert.Nil(t, res)
}

func (s *UserRepositoryTestSuite) TestFindByID() {
	t := s.T()
	ctx := context.Background()
	someUser := &models.User{
		Model: gorm.Model{
			ID: 2,
		},
		Email: "user2@example.com",
	}

	user, err := s.userRepo.CreateUser(ctx, someUser)
	assert.NoError(t, err)

	res, err := s.userRepo.FindById(ctx, user.ID)
	assert.NoError(t, err)
	assert.Equal(t, someUser.ID, res.ID)
	assert.Equal(t, someUser.Email, res.Email)
}

func (s *UserRepositoryTestSuite) TestFindByID_whenNotFound() {
	t := s.T()
	ctx := context.Background()

	res, err := s.userRepo.FindById(ctx, 23423)
	st, _ := status.FromError(err)

	assert.Equal(t, codes.NotFound, st.Code())
	assert.Error(t, err)
	assert.Nil(t, res)
}

func (s *UserRepositoryTestSuite) TestCreateUser() {
	t := s.T()
	ctx := context.Background()
	someUser := &models.User{
		Model: gorm.Model{
			ID: 111,
		},
		Email: "user111@example.com",
	}

	user, err := s.userRepo.CreateUser(ctx, someUser)
	assert.NoError(t, err)
	assert.Equal(t, uint(111), user.ID)
	assert.Equal(t, someUser.Email, user.Email)
}

func (s *UserRepositoryTestSuite) TestUpdateUser() {
	t := s.T()
	ctx := context.Background()
	someUser := &models.User{
		Model: gorm.Model{
			ID: 112,
		},
		Email: "user111@example.com",
	}

	_, _ = s.userRepo.CreateUser(ctx, someUser)

	updatedSomeUser := &models.User{
		Model: gorm.Model{
			ID: 112,
		},
		Email: "updateduser@example.com",
	}

	user, err := s.userRepo.UpdateUser(ctx, updatedSomeUser)
	assert.NoError(t, err)
	assert.Equal(t, uint(112), user.ID)
	assert.Equal(t, updatedSomeUser.Email, user.Email)
}

func (s *UserRepositoryTestSuite) TestSoftDeleteUser() {
	t := s.T()
	ctx := context.Background()
	someUser := &models.User{
		Model: gorm.Model{
			ID: 11111,
		},
		Email: "user3232111@example.com",
	}
	_, _ = s.userRepo.CreateUser(ctx, someUser)

	err := s.userRepo.SoftDeleteUser(ctx, someUser)
	assert.NoError(t, err)
}

func (s *UserRepositoryTestSuite) TestForceDeleteUser() {
	t := s.T()
	ctx := context.Background()
	someUser := &models.User{
		Model: gorm.Model{
			ID: 3232,
		},
		Email: "u1232332@example.com",
	}
	_, _ = s.userRepo.CreateUser(ctx, someUser)

	err := s.userRepo.ForceDeleteUser(ctx, someUser)
	assert.NoError(t, err)
}
