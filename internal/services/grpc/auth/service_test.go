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
	pkgerrors "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/errors"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/feature"
	"gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/auth"
)

type AuthServiceTestSuite struct {
	suite.Suite
	testServer *feature.TestServer
}

type apiErrorResponse struct {
	Error struct {
		Message string            `json:"message"`
		Type    string            `json:"type"`
		Data    map[string]string `json:"data"`
	} `json:"error"`
	Status string `json:"status"`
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
			payload:    `{"email": "test@test.com", "password": "test123123123", "passwordConfirmation": "test123123123"}`,
			httpStatus: http.StatusOK,
		},
		{
			name:       "невалидный email",
			payload:    `{"email": "testtest.com", "password": "test1231у3", "passwordConfirmation": "test1231у3"}`,
			httpStatus: http.StatusBadRequest,
		},
		{
			name:       "короткий пароль",
			payload:    `{"email": "test3@test.com", "password": "test", "passwordConfirmation": "test"}`,
			httpStatus: http.StatusBadRequest,
		},
		{
			name:       "пароли не совпадают",
			payload:    `{"email": "test3@test.com", "password": "test123123123", "passwordConfirmation": "test1231231234"}`,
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
				assert.NoError(t, err)

				var registerResp struct {
					Message string `json:"message"`
				}
				err = json.Unmarshal(body, &registerResp)
				assert.NoError(t, err)
				assert.Equal(t, "Регистрация успешна, активируйте аккаунт", registerResp.Message)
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
		strings.NewReader(`{"email": "test_login@test.com", "password": "password", "passwordConfirmation": "password"}`),
	)
	assert.NoError(t, err)
	resp.Body.Close()

	activatedPassword := "password_activated"
	s.activateUser("test_login@test.com", "password", activatedPassword)

	tests := []struct {
		name       string
		payload    string
		httpStatus int
	}{
		{
			name:       "валидный запрос",
			payload:    fmt.Sprintf(`{"email": "test_login@test.com", "password": "%s"}`, activatedPassword),
			httpStatus: http.StatusOK,
		},
		{
			name:       "неправильный пароль",
			payload:    `{"email": "test_login@test.com", "password": "password11111"}`,
			httpStatus: http.StatusUnauthorized,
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

func (s *AuthServiceTestSuite) TestLogin_PasswordExpired() {
	t := s.T()

	email := "expired_login@test.com"
	password := "password123"

	resp, err := http.Post(
		s.testServer.Server.URL+"/api/v1/register",
		"application/json",
		strings.NewReader(
			fmt.Sprintf(`{"email": "%s", "password": "%s", "passwordConfirmation": "%s"}`, email, password, password),
		),
	)
	assert.NoError(t, err)
	defer resp.Body.Close()

	activatedPassword := "password_login_expired"
	s.activateUser(email, password, activatedPassword)

	user, err := s.testServer.RepositoryManager.UserRepo.FindByEmail(context.Background(), email)
	assert.NoError(t, err)

	s.expireLatestPassword(user.ID, time.Now().Add(-time.Hour))

	loginResp, err := http.Post(
		s.testServer.Server.URL+"/api/v1/login",
		"application/json",
		strings.NewReader(
			fmt.Sprintf(`{"email": "%s", "password": "%s"}`, email, activatedPassword),
		),
	)
	assert.NoError(t, err)
	defer loginResp.Body.Close()

	body, readErr := io.ReadAll(loginResp.Body)
	assert.NoError(t, readErr)
	assert.Equal(t, http.StatusUnauthorized, loginResp.StatusCode)

	var errResp apiErrorResponse
	assert.NoError(t, json.Unmarshal(body, &errResp))
	assert.Equal(t, pkgerrors.ErrorTypeChangePassword, errResp.Error.Type)
	assert.Equal(t, models.ErrPasswordExpired.Error(), errResp.Error.Message)
}

func (s *AuthServiceTestSuite) TestLogout() {
	t := s.T()

	resp, err := http.Post(
		s.testServer.Server.URL+"/api/v1/register",
		"application/json",
		strings.NewReader(`{"email": "test_logout@test.com", "password": "password", "passwordConfirmation": "password"}`),
	)
	assert.NoError(t, err)
	defer resp.Body.Close()

	activatedPassword := "password_logout"
	s.activateUser("test_logout@test.com", "password", activatedPassword)
	tokenResp := s.loginUser("test_logout@test.com", activatedPassword)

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
		strings.NewReader(`{"email": "test_refresh_tokens@test.com", "password": "password", "passwordConfirmation": "password"}`),
	)
	assert.NoError(t, err)
	defer resp.Body.Close()

	activatedPassword := "password_refresh"
	s.activateUser("test_refresh_tokens@test.com", "password", activatedPassword)
	tokenResp := s.loginUser("test_refresh_tokens@test.com", activatedPassword)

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
			fmt.Sprintf(`{"email": "%s", "password": "%s", "passwordConfirmation": "%s"}`, email, password, password),
		),
	)
	assert.NoError(t, err)
	defer resp.Body.Close()

	activatedPassword := "password_expired"
	s.activateUser(email, password, activatedPassword)
	tokenResp := s.loginUser(email, activatedPassword)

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

	body, readErr := io.ReadAll(refreshResp.Body)
	assert.NoError(t, readErr)
	assert.Equal(t, http.StatusUnauthorized, refreshResp.StatusCode)

	var errResp apiErrorResponse
	assert.NoError(t, json.Unmarshal(body, &errResp))
	assert.Equal(t, pkgerrors.ErrorTypeChangePassword, errResp.Error.Type)
	assert.Equal(t, models.ErrPasswordExpired.Error(), errResp.Error.Message)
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
	s.Require().NoError(
		s.testServer.DatabaseClient.DB.Model(&models.User{}).
			Where("id = ?", userID).
			Update("password_change_due_at", expiresAt).Error,
	)
}

func (s *AuthServiceTestSuite) activateUser(email, currentPassword, newPassword string) {
	s.T().Helper()

	payload := fmt.Sprintf(
		`{"email": "%s", "currentPassword": "%s", "password": "%s", "passwordConfirmation": "%s"}`,
		email,
		currentPassword,
		newPassword,
		newPassword,
	)

	req, err := http.NewRequest(
		http.MethodPost,
		fmt.Sprintf("%s/api/v1/users/activate", s.testServer.Server.URL),
		strings.NewReader(payload),
	)
	s.Require().NoError(err)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	s.Require().NoError(err)
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	s.Require().NoError(err)
	s.Require().Equal(http.StatusOK, resp.StatusCode, string(body))
}

func (s *AuthServiceTestSuite) findUserByEmail(email string) *models.User {
	s.T().Helper()

	user, err := s.testServer.RepositoryManager.UserRepo.FindByEmail(context.Background(), email)
	s.Require().NoError(err)
	return user
}

func (s *AuthServiceTestSuite) loginUser(email, password string) auth.TokenResponse {
	s.T().Helper()

	resp, err := http.Post(
		s.testServer.Server.URL+"/api/v1/login",
		"application/json",
		strings.NewReader(fmt.Sprintf(`{"email": "%s", "password": "%s"}`, email, password)),
	)
	s.Require().NoError(err)
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	s.Require().NoError(err)
	s.Require().Equal(http.StatusOK, resp.StatusCode, string(body))

	var tokenResp auth.TokenResponse
	s.Require().NoError(json.Unmarshal(body, &tokenResp))
	return tokenResp
}
