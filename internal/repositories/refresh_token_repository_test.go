package repositories_test

import (
	"context"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/feature"
	"gorm.io/gorm"
	"testing"
)

type RefreshTokenRepoTestSuite struct {
	suite.Suite
	testServer *feature.TestServer
}

func TestRefreshTokenRepoSuite(t *testing.T) {
	suite.Run(t, &RefreshTokenRepoTestSuite{
		testServer: feature.NewTestServer(t),
	})
}

func (s *RefreshTokenRepoTestSuite) SetupTest() {
	s.testServer.RepositoryManager.UserRepo.ForceDeleteUser(context.Background(), &models.User{
		Model: gorm.Model{
			ID: 1,
		},
	})
}

func (s *RefreshTokenRepoTestSuite) TearDownTest() {
	s.testServer.Server.Close()
}

func (s *RefreshTokenRepoTestSuite) TestNewJwkRepository() {
	t := s.T()

	repo, err := repositories.NewRefreshTokenRepository(s.testServer.Cfg, s.testServer.DatabaseClient.DB)
	assert.NoError(t, err)
	_, ok := repo.(interfaces.RefreshTokenRepository)
	assert.True(t, ok)
}

func (s *RefreshTokenRepoTestSuite) TestFindRefreshToken() {
	t := s.T()
	repo := s.testServer.RepositoryManager.RefreshTokenRepo
	ctx := context.Background()

	notFoundRefreshToken := &models.RefreshToken{
		Token: "not_found_refresh_token",
	}
	refreshToken, err := repo.CreateRefreshToken(ctx, &models.RefreshToken{
		UserID: 1,
		Token:  "test",
		User: &models.User{
			Model: gorm.Model{
				ID: 1,
			},
		},
	})
	assert.NoError(t, err)

	tests := []struct {
		name    string
		token   *models.RefreshToken
		wantErr bool
	}{
		{
			name:    "токен найден",
			token:   refreshToken,
			wantErr: false,
		},
		{
			name:    "токен не найден",
			token:   notFoundRefreshToken,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findRefreshToken, err := repo.FindRefreshToken(ctx, tt.token.Token)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.IsType(t, &models.RefreshToken{}, findRefreshToken)
				assert.Equal(t, refreshToken.UserID, findRefreshToken.UserID)
			}
		})
	}
}

func (s *RefreshTokenRepoTestSuite) TestDeleteRefreshToken() {
	t := s.T()
	repo := s.testServer.RepositoryManager.RefreshTokenRepo
	ctx := context.Background()

	notFoundRefreshToken := &models.RefreshToken{
		Token: "not_found_refresh_token",
	}
	refreshToken, err := repo.CreateRefreshToken(ctx, &models.RefreshToken{
		UserID: 1,
		Token:  "test",
		User: &models.User{
			Model: gorm.Model{
				ID: 1,
			},
		},
	})
	assert.NoError(t, err)

	tests := []struct {
		name    string
		token   *models.RefreshToken
		wantErr bool
	}{
		{
			name:    "успешное удаление",
			token:   refreshToken,
			wantErr: false,
		},
		{
			name:    "токен не найден",
			token:   notFoundRefreshToken,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err = repo.DeleteRefreshToken(ctx, tt.token)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func (s *RefreshTokenRepoTestSuite) TestDeleteOldestUserToken() {
	t := s.T()
	repo := s.testServer.RepositoryManager.RefreshTokenRepo
	ctx := context.Background()

	err := repo.DeleteOldestUserToken(ctx, &models.User{
		Model: gorm.Model{
			ID: 1,
		},
	})
	assert.NoError(t, err)
}

func (s *RefreshTokenRepoTestSuite) TestDeleteUserTokens() {
	t := s.T()
	repo := s.testServer.RepositoryManager.RefreshTokenRepo
	ctx := context.Background()

	err := repo.DeleteUserTokens(ctx, &models.User{
		Model: gorm.Model{
			ID: 1,
		},
	})
	assert.NoError(t, err)
}
