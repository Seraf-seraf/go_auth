package repositories_test

import (
	"context"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/feature"
	"testing"
)

type ResetPasswordTokenRepositoryTestSuite struct {
	suite.Suite
	resetPasswordTokenRepo interfaces.ResetPasswordTokenRepository
	userRepo               interfaces.UserRepository
	postgresContainer      *feature.TestPostgresContainer
}

func TestResetPasswordTokenRepositoryTestSuite(t *testing.T) {
	suite.Run(t, &ResetPasswordTokenRepositoryTestSuite{})
}

func (s *ResetPasswordTokenRepositoryTestSuite) SetupSuite() {
	t := s.T()
	s.postgresContainer = feature.NewTestPostgresContainer(t)

	resetPasswordTokenRepo, err := repositories.NewResetPasswordTokenRepository(s.postgresContainer.Client.DB)
	require.NoError(t, err)
	s.resetPasswordTokenRepo = resetPasswordTokenRepo

	userRepo, err := repositories.NewUserRepository(s.postgresContainer.Client.DB)
	require.NoError(t, err)
	s.userRepo = userRepo
}

func (s *ResetPasswordTokenRepositoryTestSuite) TearDownSuite() {
	s.postgresContainer.Close(s.T())
}

func (s *ResetPasswordTokenRepositoryTestSuite) TestNewResetPasswordTokenRepository_whenGormIsNil() {
	t := s.T()

	repo, err := repositories.NewResetPasswordTokenRepository(nil)
	assert.Error(t, err)
	assert.Nil(t, repo)
}

func (s *ResetPasswordTokenRepositoryTestSuite) TestCreateResetPasswordToken() {
	t := s.T()
	ctx := context.Background()

	resetPasswordToken := s.createUserWithToken("testCreate@mail.com", "testCreateToken")

	res, err := s.resetPasswordTokenRepo.FindResetPasswordToken(ctx, resetPasswordToken.Token)
	assert.NoError(t, err)
	assert.Equal(t, "testCreateToken", res.Token)
}

func (s *ResetPasswordTokenRepositoryTestSuite) TestFindResetPasswordToken() {
	t := s.T()
	ctx := context.Background()

	s.createUserWithToken("testFind@mail.com", "testFindToken")

	resetPasswordToken, err := s.resetPasswordTokenRepo.FindResetPasswordToken(ctx, "testFindToken")
	assert.NoError(t, err)
	assert.Equal(t, "testFindToken", resetPasswordToken.Token)
}

func (s *ResetPasswordTokenRepositoryTestSuite) TestFindResetPasswordToken_whenNotFound() {
	t := s.T()
	ctx := context.Background()

	resetPasswordToken, err := s.
		resetPasswordTokenRepo.
		FindResetPasswordToken(ctx, "testFindNotFoundToken")

	assert.Error(t, err)
	assert.Nil(t, resetPasswordToken)
}

func (s *ResetPasswordTokenRepositoryTestSuite) TestDeleteResetPasswordToken() {
	t := s.T()
	ctx := context.Background()

	resetPasswordToken := s.createUserWithToken("testDelete2@mail.com", "testDelete2Token")
	err := s.resetPasswordTokenRepo.DeleteResetPasswordToken(ctx, resetPasswordToken)
	assert.NoError(t, err)
}

func (s *ResetPasswordTokenRepositoryTestSuite) TestDeleteUserTokens() {
	t := s.T()
	ctx := context.Background()

	s.createUserWithToken("testDelete3@mail.com", "testDelete3Token")
	user, err := s.userRepo.FindByEmail(ctx, "testDelete3@mail.com")
	assert.NoError(t, err)

	err = s.resetPasswordTokenRepo.DeleteUserTokens(ctx, user)
	assert.NoError(t, err)
}

func (s *ResetPasswordTokenRepositoryTestSuite) createUserWithToken(
	email,
	token string,
) *models.ResetPasswordToken {
	t := s.T()
	t.Helper()

	user, err := s.userRepo.CreateUser(context.Background(), &models.User{Email: email})
	assert.NoError(t, err)
	assert.IsType(t, &models.User{}, user)

	resetPasswordToken, err := s.
		resetPasswordTokenRepo.
		CreateResetPasswordToken(
			context.Background(),
			&models.ResetPasswordToken{
				Token: token,
				User:  user,
			},
		)
	assert.NoError(t, err)
	assert.Equal(t, token, resetPasswordToken.Token)

	return resetPasswordToken
}
