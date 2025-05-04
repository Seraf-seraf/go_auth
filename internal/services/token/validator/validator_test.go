package validator_test

import (
	"context"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/key"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token/types"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token/validator"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/feature"
	mock "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/mocks"
	"gorm.io/gorm"
	"testing"
	"time"
)

func TestNewValidator(t *testing.T) {
	refreshTokenRepo := mock.NewRefreshTokenRepository()
	resetPasswordTokenRepo := mock.NewResetPasswordTokenRepository()
	keyService := &key.Service{}

	v, err := validator.NewValidator(refreshTokenRepo, resetPasswordTokenRepo, keyService)
	assert.NoError(t, err)
	assert.IsType(t, &validator.Validator{}, v)
}

type ValidatorTestSuite struct {
	suite.Suite
	testServer *feature.TestServer
}

func TestValidatorTestSuite(t *testing.T) {
	suite.Run(t, &ValidatorTestSuite{
		testServer: feature.NewTestServer(t),
	})
}

func (s *ValidatorTestSuite) SetupTest() {
	s.testServer.RepositoryManager.UserRepo.ForceDeleteUser(context.Background(), &models.User{
		Model: gorm.Model{
			ID: 1,
		},
	})
}

func (s *ValidatorTestSuite) TearDownSuite() {
	s.testServer.Server.Close()
}

func (s *ValidatorTestSuite) TestValidateTokenByType_RefreshToken() {
	t := s.T()
	ctx := context.Background()
	user := &models.User{Model: gorm.Model{ID: 1}}

	now := time.Now().UTC()
	validRefreshToken, _ := s.testServer.TokenService.NewRefreshToken(ctx, user)

	expiredRefreshToken, _ := s.testServer.RepositoryManager.RefreshTokenRepo.CreateRefreshToken(ctx, &models.RefreshToken{
		UserID:    user.ID,
		Token:     "expired_refresh_token",
		ExpiresAt: now.Add(-10 * time.Minute),
		CreatedAt: &now,
		User:      user,
	})

	tests := []struct {
		name         string
		token        string
		expectedErr  error
		expectedType any
	}{
		{
			name:         "валидный refresh токен",
			token:        validRefreshToken.Token,
			expectedType: &models.RefreshToken{},
		},
		{
			name:        "просроченный refresh токен",
			token:       expiredRefreshToken.Token,
			expectedErr: models.ErrRefreshTokenExpired,
		},
		{
			name:        "refresh токен не найден",
			token:       "not_existing_token",
			expectedErr: models.ErrRefreshTokenNotFound,
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			result, err := s.testServer.TokenService.ValidateTokenByType(ctx, tt.token, types.RefreshToken)
			if tt.expectedErr != nil {
				assert.ErrorIs(t, err, tt.expectedErr)
			} else {
				assert.NoError(t, err)
				assert.IsType(t, tt.expectedType, result)
				assert.Equal(t, tt.token, result.(*models.RefreshToken).Token)

				userID, err := result.GetUserID()
				assert.NoError(t, err)
				assert.Equal(t, user.ID, userID)
			}
		})
	}
}

func (s *ValidatorTestSuite) TestValidateTokenByType_ResetPasswordToken() {
	t := s.T()
	ctx := context.Background()
	user := &models.User{Model: gorm.Model{ID: 1}}

	now := time.Now().UTC()
	validResetToken, _ := s.testServer.TokenService.NewResetPasswordToken(ctx, user)

	expiredResetToken, _ := s.testServer.RepositoryManager.ResetPasswordTokenRepo.CreateResetPasswordToken(ctx, &models.ResetPasswordToken{
		UserID:    user.ID,
		Token:     "expired_reset_token",
		ExpiresAt: now.Add(-10 * time.Minute),
		CreatedAt: &now,
		User:      user,
	})

	tests := []struct {
		name         string
		token        string
		expectedErr  error
		expectedType any
	}{
		{
			name:         "валидный токен сброса пароля",
			token:        validResetToken.Token,
			expectedErr:  nil,
			expectedType: &models.ResetPasswordToken{},
		},
		{
			name:        "просроченный токен сброса пароля",
			token:       expiredResetToken.Token,
			expectedErr: models.ErrResetPasswordTokenExpired,
		},
		{
			name:        "токен сброса пароля не найден",
			token:       "not_existing_token",
			expectedErr: models.ErrResetPasswordTokenNotFound,
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			result, err := s.testServer.TokenService.ValidateTokenByType(ctx, tt.token, types.ResetPasswordToken)
			if tt.expectedErr != nil {
				assert.ErrorIs(t, err, tt.expectedErr)
			} else {
				assert.NoError(t, err)
				assert.IsType(t, tt.expectedType, result)
				assert.Equal(t, tt.token, result.(*models.ResetPasswordToken).Token)

				userID, err := result.GetUserID()
				assert.NoError(t, err)
				assert.Equal(t, user.ID, userID)
			}
		})
	}
}

func (s *ValidatorTestSuite) TestValidateTokenByType_AccessToken() {
	t := s.T()
	ctx := context.Background()
	user := &models.User{Model: gorm.Model{ID: 1}}

	accessToken, err := s.testServer.TokenService.NewAccessToken(user)
	assert.NoError(t, err)

	result, err := s.testServer.TokenService.ValidateTokenByType(ctx, accessToken.Jwt.Raw, types.AccessToken)
	assert.NoError(t, err)
	assert.IsType(t, &models.AccessToken{}, result)

	userID, err := result.GetUserID()
	assert.NoError(t, err)
	assert.Equal(t, user.ID, userID)
}
