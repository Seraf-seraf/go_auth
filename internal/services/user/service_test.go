package user_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/feature"
	"gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/auth"
)

type UpdateUserResponse struct {
	Data *UserDTO `json:"data,omitempty"`
}

type UpdatePasswordResponse struct {
	Data *UserDTO `json:"data,omitempty"`
}

type UserDTO struct {
	ID        string `json:"ID,omitempty"`
	Email     string `json:"email,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

type UserServiceTestSuite struct {
	suite.Suite
	testServer *httptest.Server
}

func TestUserServiceTestSuite(t *testing.T) {
	suite.Run(t, &UserServiceTestSuite{
		testServer: feature.NewTestServer(t).Server,
	})
}

func (s *UserServiceTestSuite) TearDownSuite() {
	s.testServer.Close()
}

func (s *UserServiceTestSuite) TestUpdateUser() {
	t := s.T()
	// создаю пользователя
	req, err := http.NewRequest(
		http.MethodPost,
		s.testServer.URL+"/api/v1/register",
		strings.NewReader(`{"email": "test@test.com", "password": "password", "password_confirmation": "password"}`),
	)
	assert.NoError(t, err)

	req.Header.Set("Content-Type", "application/json")

	client := http.Client{}
	resp, err := client.Do(req)
	assert.NoError(t, err)
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)

	var tokenResp auth.TokenResponse
	err = json.Unmarshal(body, &tokenResp)
	assert.NoError(t, err)

	userID, err := extractSubjectFromJWT(tokenResp.AccessToken)
	assert.NoError(t, err, "Ошибка получения subject из токена")

	tests := []struct {
		name       string
		userID     string
		email      string
		token      string
		httpStatus int
	}{
		{
			name:       "валидный payload",
			userID:     userID,
			email:      "test123@test.com",
			token:      "Bearer " + tokenResp.AccessToken,
			httpStatus: http.StatusOK,
		},
		{
			name:       "валидный email",
			userID:     userID,
			email:      "test@test.com",
			token:      "Bearer " + tokenResp.AccessToken,
			httpStatus: http.StatusOK,
		},
		{
			name:       "неверный формат почты",
			userID:     userID,
			email:      "testtest.com",
			token:      "Bearer " + tokenResp.AccessToken,
			httpStatus: http.StatusBadRequest,
		},
		{
			name:       "другой id пользователя",
			userID:     "2",
			email:      "test@test.com",
			token:      "Bearer " + tokenResp.AccessToken,
			httpStatus: http.StatusForbidden,
		},
		{
			name:       "пользователь не аутентифицирован",
			userID:     userID,
			token:      "",
			email:      "test@test.com",
			httpStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err = http.NewRequest(
				http.MethodPatch,
				s.testServer.URL+"/api/v1/users/"+tt.userID,
				strings.NewReader(
					fmt.Sprintf(`{"email": "%s"}`, tt.email),
				),
			)
			assert.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", tt.token)

			client = http.Client{}
			resp, err := client.Do(req)
			assert.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, tt.httpStatus, resp.StatusCode)

			if tt.httpStatus == http.StatusOK {
				body, err = io.ReadAll(resp.Body)
				assert.NoError(t, err)

				var updateUserResponse UpdateUserResponse
				err = json.Unmarshal(body, &updateUserResponse)
				assert.NoError(t, err)
				assert.Equal(t, tt.userID, updateUserResponse.Data.ID)
				assert.Equal(t, tt.email, updateUserResponse.Data.Email)
			}
		})
	}
}

func (s *UserServiceTestSuite) TestUpdateUserPassword() {
	t := s.T()

	userEmail := "test_update_password@test.com"
	currentPassword := "password123"
	originalPassword := currentPassword

	req, err := http.NewRequest(
		http.MethodPost,
		s.testServer.URL+"/api/v1/register",
		strings.NewReader(
			fmt.Sprintf(
				`{"email": "%s", "password": "%s", "password_confirmation": "%s"}`,
				userEmail,
				currentPassword,
				currentPassword,
			),
		),
	)
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	client := http.Client{}
	resp, err := client.Do(req)
	assert.NoError(t, err)
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	assert.NoError(t, err)

	var tokenResp auth.TokenResponse
	err = json.Unmarshal(body, &tokenResp)
	assert.NoError(t, err)

	userID, err := extractSubjectFromJWT(tokenResp.AccessToken)
	assert.NoError(t, err, "Ошибка получения subject из токена")

	userIDUint, err := strconv.ParseUint(userID, 10, 64)
	assert.NoError(t, err)
	anotherUserID := strconv.FormatUint(userIDUint+1, 10)

	buildPayload := func(currentPass, newPass, confirmation string) string {
		return fmt.Sprintf(
			`{"currentPassword": "%s", "password": "%s", "passwordConfirmation": "%s"}`,
			currentPass,
			newPass,
			confirmation,
		)
	}

	validToken := "Bearer " + tokenResp.AccessToken
	newPassword := "newPassword456"

	tests := []struct {
		name                   string
		userID                 string
		token                  string
		currentPass            string
		newPass                string
		confirmation           string
		httpStatus             int
		expectPasswordUpdated  bool
		expectedSuccessfulPass string
	}{
		{
			name:         "пользователь не аутентифицирован",
			userID:       userID,
			token:        "",
			currentPass:  currentPassword,
			newPass:      newPassword,
			confirmation: newPassword,
			httpStatus:   http.StatusUnauthorized,
		},
		{
			name:         "другой id пользователя",
			userID:       anotherUserID,
			token:        validToken,
			currentPass:  currentPassword,
			newPass:      newPassword,
			confirmation: newPassword,
			httpStatus:   http.StatusForbidden,
		},
		{
			name:         "неверный текущий пароль",
			userID:       userID,
			token:        validToken,
			currentPass:  "wrongpass123",
			newPass:      newPassword,
			confirmation: newPassword,
			httpStatus:   http.StatusUnauthorized,
		},
		{
			name:         "подтверждение пароля не совпадает",
			userID:       userID,
			token:        validToken,
			currentPass:  currentPassword,
			newPass:      newPassword,
			confirmation: "anotherPassword789",
			httpStatus:   http.StatusBadRequest,
		},
		{
			name:                   "валидный payload",
			userID:                 userID,
			token:                  validToken,
			currentPass:            currentPassword,
			newPass:                newPassword,
			confirmation:           newPassword,
			httpStatus:             http.StatusOK,
			expectPasswordUpdated:  true,
			expectedSuccessfulPass: newPassword,
		},
		{
			name:         "пароль уже использовался ранее",
			userID:       userID,
			token:        validToken,
			currentPass:  newPassword,
			newPass:      originalPassword,
			confirmation: originalPassword,
			httpStatus:   http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload := buildPayload(tt.currentPass, tt.newPass, tt.confirmation)

			req, err := http.NewRequest(
				http.MethodPatch,
				fmt.Sprintf("%s/api/v1/users/%s/update_password", s.testServer.URL, tt.userID),
				strings.NewReader(payload),
			)
			assert.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")
			if tt.token != "" {
				req.Header.Set("Authorization", tt.token)
			}

			client := http.Client{}
			resp, err := client.Do(req)
			assert.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, tt.httpStatus, resp.StatusCode)

			if tt.httpStatus == http.StatusOK {
				body, err := io.ReadAll(resp.Body)
				assert.NoError(t, err)

				var updatePasswordResponse UpdatePasswordResponse
				err = json.Unmarshal(body, &updatePasswordResponse)
				assert.NoError(t, err)
				assert.NotNil(t, updatePasswordResponse.Data)
				assert.Equal(t, userID, updatePasswordResponse.Data.ID)
				assert.Equal(t, userEmail, updatePasswordResponse.Data.Email)
			}

			if tt.expectPasswordUpdated {
				assertPasswordStatus := func(password string) int {
					loginReq, err := http.NewRequest(
						http.MethodPost,
						s.testServer.URL+"/api/v1/login",
						strings.NewReader(
							fmt.Sprintf(`{"email": "%s", "password": "%s"}`, userEmail, password),
						),
					)
					assert.NoError(t, err)
					loginReq.Header.Set("Content-Type", "application/json")

					loginClient := http.Client{}
					loginResp, err := loginClient.Do(loginReq)
					assert.NoError(t, err)
					defer loginResp.Body.Close()
					_, _ = io.ReadAll(loginResp.Body)

					return loginResp.StatusCode
				}

				assert.Equal(t, http.StatusOK, assertPasswordStatus(tt.expectedSuccessfulPass))
				assert.Equal(t, http.StatusUnauthorized, assertPasswordStatus(currentPassword))

				currentPassword = tt.expectedSuccessfulPass
			}
		})
	}
}

// extractSubjectFromJWT достаёт поле "sub" из JWT без проверки подписи
func extractSubjectFromJWT(token string) (string, error) {
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return "", fmt.Errorf("invalid JWT format")
	}
	payloadSegment := parts[1]
	payloadBytes, err := base64.RawURLEncoding.DecodeString(payloadSegment)
	if err != nil {
		return "", err
	}
	var payload map[string]any
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return "", err
	}
	if sub, ok := payload["sub"].(string); ok {
		return sub, nil
	}

	if f, ok := payload["sub"].(float64); ok {
		return fmt.Sprintf("%d", int64(f)), nil
	}
	return "", fmt.Errorf("sub not found in token")
}
