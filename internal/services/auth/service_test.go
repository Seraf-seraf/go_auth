package auth_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/feature"
	"gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/auth"
)

type AuthServiceTestSuite struct {
	suite.Suite
	testServer *feature.TestServer
}

func (s *AuthServiceTestSuite) SetupTest() {
	s.testServer = feature.NewTestServer(s.T())
}

func TestAuthServiceTestSuite(t *testing.T) {
	suite.Run(t, &AuthServiceTestSuite{
		testServer: feature.NewTestServer(t),
	})
}

func (s *AuthServiceTestSuite) TearDownSuite() {
	s.testServer.Server.Close()
}

func (s *AuthServiceTestSuite) TestRegister() {
	t := s.T()

	tests := []struct {
		name       string
		payload    string
		httpStatus int
	}{
		{
			name:       "валидный запрос",
			payload:    `{"email": "test@test.com", "password": "test123123123", "password_confirmation": "test123123123"}`,
			httpStatus: http.StatusOK,
		},
		{
			name:       "невалидный email",
			payload:    `{"email": "testtest.com", "password": "test1231у3", "password_confirmation": "test1231у3"}`,
			httpStatus: http.StatusBadRequest,
		},
		{
			name:       "короткий пароль",
			payload:    `{"email": "test3@test.com", "password": "test", "password_confirmation": "test"}`,
			httpStatus: http.StatusBadRequest,
		},
		{
			name:       "пароли не совпадают",
			payload:    `{"email": "test3@test.com", "password": "test123123123", "password_confirmation": "test1231231234"}`,
			httpStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodPost, s.testServer.Server.URL+"/api/v1/register", strings.NewReader(tt.payload))
			assert.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")

			client := http.Client{}
			resp, err := client.Do(req)
			assert.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, tt.httpStatus, resp.StatusCode)
			if tt.httpStatus == http.StatusOK {
				body, err := io.ReadAll(resp.Body)

				var tokenResp auth.TokenResponse
				err = json.Unmarshal(body, &tokenResp)
				assert.NoError(t, err)
				assert.IsType(t, &auth.TokenResponse{}, &tokenResp)
				assert.NotEmpty(t, tokenResp.AccessToken)
				assert.NotEmpty(t, tokenResp.RefreshToken)
			}
		})
	}
}

func (s *AuthServiceTestSuite) TestLogin() {
	t := s.T()

	// test user for login
	resp, err := http.Post(
		s.testServer.Server.URL+"/api/v1/register",
		"application/json",
		strings.NewReader(`{"email": "test_login@test.com", "password": "password", "password_confirmation": "password"}`),
	)
	resp.Body.Close()
	assert.NoError(t, err)

	tests := []struct {
		name       string
		payload    string
		httpStatus int
	}{
		{
			"валидный запрос",
			`{"email": "test_login@test.com", "password": "password"}`,
			http.StatusOK,
		},
		{
			"неправильный пароль",
			`{"email": "test_login@test.com", "password": "password11111"}`,
			http.StatusUnauthorized,
		},
		{
			"неправильный формат почты",
			`{"email": "test_logintest.com", "password": "p"}`,
			http.StatusBadRequest,
		},
		{
			"пользователь не существует",
			`{"email": "test_login2222@test.com", "password": "password"}`,
			http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err = http.Post(
				s.testServer.Server.URL+"/api/v1/login",
				"application/json",
				strings.NewReader(tt.payload),
			)
			defer resp.Body.Close()
			assert.NoError(t, err)
			assert.Equal(t, tt.httpStatus, resp.StatusCode)

			if tt.httpStatus == http.StatusOK {
				body, err := io.ReadAll(resp.Body)

				var tokenResp auth.TokenResponse
				err = json.Unmarshal(body, &tokenResp)
				assert.NoError(t, err)
				assert.IsType(t, &auth.TokenResponse{}, &tokenResp)
				assert.NotEmpty(t, tokenResp.AccessToken)
				assert.NotEmpty(t, tokenResp.RefreshToken)
			}
		})
	}
}

func (s *AuthServiceTestSuite) TestLogout() {
	t := s.T()

	resp, err := http.Post(
		s.testServer.Server.URL+"/api/v1/register",
		"application/json",
		strings.NewReader(`{"email": "test_logout@test.com", "password": "password", "password_confirmation": "password"}`),
	)
	assert.NoError(t, err)
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	assert.NoError(t, err)

	var tokenResp auth.TokenResponse
	err = json.Unmarshal(body, &tokenResp)
	assert.NoError(t, err)
	assert.IsType(t, &auth.TokenResponse{}, &tokenResp)

	tests := []struct {
		name       string
		header     string
		token      string
		httpStatus int
	}{
		{
			name:       "Неправильный заголовок",
			header:     "Authorization",
			token:      tokenResp.RefreshToken,
			httpStatus: http.StatusUnauthorized,
		},
		{
			name:       "Неправильный токен",
			header:     "X-Refresh-Token",
			token:      tokenResp.AccessToken,
			httpStatus: http.StatusUnauthorized,
		},
		{
			name:       "Успешный выход",
			header:     "X-Refresh-Token",
			token:      tokenResp.RefreshToken,
			httpStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.httpStatus == http.StatusOK {
			}

			req, err := http.NewRequest(http.MethodPost, s.testServer.Server.URL+"/api/v1/logout", nil)
			assert.NoError(t, err)

			req.Header = http.Header{}
			req.Header.Set(tt.header, tt.token)

			client := &http.Client{}
			respLogout, err := client.Do(req)
			assert.NoError(t, err)
			defer respLogout.Body.Close()

			assert.Equal(t, tt.httpStatus, respLogout.StatusCode)

			if tt.httpStatus == http.StatusOK {
				var logoutResp auth.LogoutResponse
				body, err := io.ReadAll(respLogout.Body)
				assert.NoError(t, err)
				err = json.Unmarshal(body, &logoutResp)
				assert.NoError(t, err)
			}
		})
	}
}

func (s *AuthServiceTestSuite) TestGetJWK() {
	t := s.T()

	resp, err := http.Get(s.testServer.Server.URL + "/api/v1/.well-known/jwks.json")
	defer resp.Body.Close()
	assert.NoError(t, err)

	var jwkResp auth.GetJwkSetResponse
	body, err := io.ReadAll(resp.Body)
	assert.NoError(t, err)
	err = json.Unmarshal(body, &jwkResp)
	assert.NoError(t, err)
	assert.IsType(t, &auth.GetJwkSetResponse{}, &jwkResp)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func (s *AuthServiceTestSuite) TestRefreshTokens() {
	t := s.T()

	resp, err := http.Post(
		s.testServer.Server.URL+"/api/v1/register",
		"application/json",
		strings.NewReader(`{"email": "test_refresh_tokens@test.com", "password": "password", "password_confirmation": "password"}`),
	)
	assert.NoError(t, err)
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	assert.NoError(t, err)

	var tokenResp auth.TokenResponse
	err = json.Unmarshal(body, &tokenResp)
	assert.NoError(t, err)
	assert.IsType(t, &auth.TokenResponse{}, &tokenResp)

	tests := []struct {
		name       string
		header     string
		token      string
		httpStatus int
	}{
		{
			name:       "валидный refresh токен и заголовок",
			header:     "X-Refresh-Token",
			token:      tokenResp.RefreshToken,
			httpStatus: http.StatusOK,
		},
		{
			name:       "невалидный refresh токен",
			header:     "X-Refresh-Token",
			token:      tokenResp.AccessToken,
			httpStatus: http.StatusUnauthorized,
		},
		{
			name:       "невалидный refresh токен и заголовок",
			header:     "Authorization",
			token:      tokenResp.AccessToken,
			httpStatus: http.StatusUnauthorized,
		},
		{
			name:       "невалидный заголовок",
			header:     "Authorization",
			token:      tokenResp.RefreshToken,
			httpStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodPost, s.testServer.Server.URL+"/api/v1/refresh_tokens", nil)
			assert.NoError(t, err)

			req.Header.Set(tt.header, tt.token)

			client := &http.Client{}
			resp, err := client.Do(req)
			assert.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, tt.httpStatus, resp.StatusCode)

			if tt.httpStatus == http.StatusOK {
				var tokenResp auth.TokenResponse
				body, err := io.ReadAll(resp.Body)
				assert.NoError(t, err)
				err = json.Unmarshal(body, &tokenResp)
				assert.NoError(t, err)
				assert.NotEmpty(t, tokenResp.AccessToken)
				assert.NotEmpty(t, tokenResp.RefreshToken)
			}
		})
	}
}

func (s *AuthServiceTestSuite) TestRefreshTokens_PasswordExpired() {
	t := s.T()

	email := "expired_refresh@test.com"
	password := "password123"

	resp, err := http.Post(
		s.testServer.Server.URL+"/api/v1/register",
		"application/json",
		strings.NewReader(
			fmt.Sprintf(`{"email": "%s", "password": "%s", "password_confirmation": "%s"}`, email, password, password),
		),
	)
	assert.NoError(t, err)
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	assert.NoError(t, err)

	var tokenResp auth.TokenResponse
	err = json.Unmarshal(body, &tokenResp)
	assert.NoError(t, err)

	user, err := s.testServer.RepositoryManager.UserRepo.FindByEmail(context.Background(), email)
	assert.NoError(t, err)

	// принудительно истекаем пароль
	s.expireLatestPassword(user.ID, time.Now().Add(-time.Hour))

	req, err := http.NewRequest(http.MethodPost, s.testServer.Server.URL+"/api/v1/refresh_tokens", nil)
	assert.NoError(t, err)
	req.Header.Set("X-Refresh-Token", tokenResp.RefreshToken)

	client := &http.Client{}
	refreshResp, err := client.Do(req)
	assert.NoError(t, err)
	defer refreshResp.Body.Close()

	assert.Equal(t, http.StatusUnauthorized, refreshResp.StatusCode)
}

func (s *AuthServiceTestSuite) expireLatestPassword(userID uint, expiresAt time.Time) {
	s.T().Helper()

	var history models.PasswordHistory
	err := s.testServer.DatabaseClient.DB.
		Where("user_id = ?", userID).
		Order("created_at DESC, id DESC").
		First(&history).Error
	s.Require().NoError(err)

	history.ExpiresAt = expiresAt
	s.Require().NoError(s.testServer.DatabaseClient.DB.Save(&history).Error)
}
