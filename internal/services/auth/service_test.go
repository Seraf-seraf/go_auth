package auth_test

import (
	"encoding/json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/feature"
	"gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/auth"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type AuthServiceTestSuite struct {
	suite.Suite
	testServer *httptest.Server
}

func TestAuthServiceTestSuite(t *testing.T) {
	suite.Run(t, &AuthServiceTestSuite{})
}

func (s *AuthServiceTestSuite) SetupSuite() {
	t := s.T()
	s.testServer = feature.NewTestSerer(t)
}

func (s *AuthServiceTestSuite) TearDownSuite() {
	s.testServer.Close()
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
			payload:    `{"email": "test@test.com", "password": "test123123123"}`,
			httpStatus: http.StatusOK,
		},
		{
			name:       "невалидный email",
			payload:    `{"email": "testtest.com", "password": "test1231у3"}`,
			httpStatus: http.StatusBadRequest,
		},
		{
			name:       "короткий пароль",
			payload:    `{"email": "test3@test.com", "password": "test"}`,
			httpStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodPost, s.testServer.URL+"/api/v1/register", strings.NewReader(tt.payload))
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
		s.testServer.URL+"/api/v1/register",
		"application/json",
		strings.NewReader(`{"email": "test_login@test.com", "password": "password"}`),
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
				s.testServer.URL+"/api/v1/login",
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
		s.testServer.URL+"/api/v1/register",
		"application/json",
		strings.NewReader(`{"email": "test_logout@test.com", "password": "password"}`),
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
		token      string
		httpStatus int
	}{
		{
			name:       "Неправильный префикс Bearer",
			token:      "Beare_r " + tokenResp.RefreshToken,
			httpStatus: http.StatusUnauthorized,
		},
		{
			name:       "Отсутствует заголовок Authorization",
			token:      "",
			httpStatus: http.StatusUnauthorized,
		},
		{
			name:       "Пустой токен",
			token:      "Bearer ",
			httpStatus: http.StatusUnauthorized,
		},
		{
			name:       "Неправильный токен",
			token:      "Bearer " + tokenResp.AccessToken,
			httpStatus: http.StatusUnauthorized,
		},
		{
			name:       "Успешный выход",
			token:      "Bearer " + tokenResp.RefreshToken,
			httpStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodPost, s.testServer.URL+"/api/v1/logout", nil)
			assert.NoError(t, err)

			req.Header.Set("Authorization", tt.token)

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

	resp, err := http.Get(s.testServer.URL + "/api/v1/.well-known/jwks.json")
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

// unimplemented handler
func (s *AuthServiceTestSuite) TestGenerateResetPasswordToken() {
	t := s.T()

	resp, err := http.Post(
		s.testServer.URL+"/api/v1/recovery_password",
		"application/json",
		strings.NewReader(`{"email": "test_reset_password@test.com"}`),
	)
	defer resp.Body.Close()
	assert.NoError(t, err)

	var genResPassToken auth.ResetPasswordResponse
	body, err := io.ReadAll(resp.Body)
	assert.NoError(t, err)
	err = json.Unmarshal(body, &genResPassToken)
	assert.NoError(t, err)
	assert.IsType(t, &auth.ResetPasswordResponse{}, &genResPassToken)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "unimplemented handler", genResPassToken.Message)
}

// unimplemented handler
func (s *AuthServiceTestSuite) TestResetPassword() {
	t := s.T()

	req, err := http.NewRequest(
		http.MethodPost,
		s.testServer.URL+"/api/v1/reset_password",
		strings.NewReader(`{"newPassword": "new_password"}`),
	)
	assert.NoError(t, err)

	req.Header.Set("Authorization", "Bearer unimplemented token")

	client := &http.Client{}
	resp, err := client.Do(req)
	assert.NoError(t, err)
	defer resp.Body.Close()

	var resPassResp auth.ResetPasswordResponse
	body, err := io.ReadAll(resp.Body)
	assert.NoError(t, err)
	err = json.Unmarshal(body, &resPassResp)
	assert.NoError(t, err)
	assert.IsType(t, &auth.ResetPasswordResponse{}, &resPassResp)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "unimplemented handler", resPassResp.Message)
}

func (s *AuthServiceTestSuite) TestRefreshTokens() {
	t := s.T()

	resp, err := http.Post(
		s.testServer.URL+"/api/v1/register",
		"application/json",
		strings.NewReader(`{"email": "test_refresh_tokens@test.com", "password": "password"}`),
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
		token      string
		httpStatus int
	}{
		{
			"валидный access токен",
			"Bearer " + tokenResp.RefreshToken,
			http.StatusOK,
		},
		{
			"неверный токен",
			"Bearer " + tokenResp.AccessToken,
			http.StatusUnauthorized,
		},
		{
			"нет префикса у токена",
			"",
			http.StatusUnauthorized,
		},
		{
			"пустой токен",
			"Bearer ",
			http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodPost, s.testServer.URL+"/api/v1/refresh_tokens", nil)
			assert.NoError(t, err)

			req.Header.Set("Authorization", tt.token)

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
