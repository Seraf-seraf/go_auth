package user_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/utils"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/feature"
	"gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/v2/gen/auth"
)

type UpdateUserResponse struct {
	Data *UserDTO `json:"data,omitempty"`
}

type UpdatePasswordResponse struct {
	Data *UserDTO `json:"data,omitempty"`
}

type ErrorResponse struct {
	Error  string `json:"error,omitempty"`
	Status string `json:"status,omitempty"`
}

type UserDTO struct {
	ID        string `json:"ID,omitempty"`
	Email     string `json:"email,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

type UserServiceTestSuite struct {
	suite.Suite
	testServer *feature.TestServer
}

func TestUserServiceTestSuite(t *testing.T) {
	suite.Run(t, &UserServiceTestSuite{
		testServer: feature.NewTestServer(t),
	})
}

func (s *UserServiceTestSuite) TearDownSuite() {
	s.testServer.Server.Close()
}

func (s *UserServiceTestSuite) TestUpdateUser() {
	t := s.T()
	// создаю пользователя
	req, err := http.NewRequest(
		http.MethodPost,
		s.testServer.Server.URL+"/api/v1/register",
		strings.NewReader(`{"email": "test@test.com", "password": "password", "passwordConfirmation": "password"}`),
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
				s.testServer.Server.URL+"/api/v1/users/"+tt.userID,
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
		s.testServer.Server.URL+"/api/v1/register",
		strings.NewReader(
			fmt.Sprintf(
				`{"email": "%s", "password": "%s", "passwordConfirmation": "%s"}`,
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
	userIDValue := uint(userIDUint)

	anotherUserEmail := "test_update_password_another@test.com"
	anotherUserPassword := "password456"
	req, err = http.NewRequest(
		http.MethodPost,
		s.testServer.Server.URL+"/api/v1/register",
		strings.NewReader(
			fmt.Sprintf(
				`{"email": "%s", "password": "%s", "passwordConfirmation": "%s"}`,
				anotherUserEmail,
				anotherUserPassword,
				anotherUserPassword,
			),
		),
	)
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	resp, err = client.Do(req)
	assert.NoError(t, err)
	defer resp.Body.Close()

	body, err = io.ReadAll(resp.Body)
	assert.NoError(t, err)

	var anotherTokenResp auth.TokenResponse
	err = json.Unmarshal(body, &anotherTokenResp)
	assert.NoError(t, err)

	anotherUserID, err := extractSubjectFromJWT(anotherTokenResp.AccessToken)
	assert.NoError(t, err, "Ошибка получения subject из токена")

	anotherUserIDUint, err := strconv.ParseUint(anotherUserID, 10, 64)
	assert.NoError(t, err)
	anotherUserIDValue := uint(anotherUserIDUint)

	maturePasswordAge := 49 * time.Hour
	setPasswordAge := func(targetUserID uint, age time.Duration) time.Time {
		createdAt := time.Now().Add(-age)
		s.setLatestPasswordHistory(targetUserID, createdAt)
		return createdAt.Add(s.testServer.Cfg.Auth.MinPasswordAge)
	}

	userIDLookup := map[string]uint{
		userID:        userIDValue,
		anotherUserID: anotherUserIDValue,
	}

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
		passwordAge            time.Duration
		verifyMinAgeMessage    bool
	}{
		{
			name:         "пользователь не аутентифицирован",
			userID:       userID,
			token:        "",
			currentPass:  currentPassword,
			newPass:      newPassword,
			confirmation: newPassword,
			httpStatus:   http.StatusUnauthorized,
			passwordAge:  maturePasswordAge,
		},
		{
			name:         "другой id пользователя",
			userID:       anotherUserID,
			token:        validToken,
			currentPass:  anotherUserPassword,
			newPass:      newPassword,
			confirmation: newPassword,
			httpStatus:   http.StatusForbidden,
			passwordAge:  maturePasswordAge,
		},
		{
			name:         "неверный текущий пароль",
			userID:       userID,
			token:        validToken,
			currentPass:  "wrongpass123",
			newPass:      newPassword,
			confirmation: newPassword,
			httpStatus:   http.StatusUnauthorized,
			passwordAge:  maturePasswordAge,
		},
		{
			name:         "подтверждение пароля не совпадает",
			userID:       userID,
			token:        validToken,
			currentPass:  currentPassword,
			newPass:      newPassword,
			confirmation: "anotherPassword789",
			httpStatus:   http.StatusBadRequest,
			passwordAge:  maturePasswordAge,
		},
		{
			name:                "минимальный срок действия пароля",
			userID:              userID,
			token:               validToken,
			currentPass:         currentPassword,
			newPass:             "blockedPass123",
			confirmation:        "blockedPass123",
			httpStatus:          http.StatusForbidden,
			passwordAge:         time.Hour,
			verifyMinAgeMessage: true,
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
			passwordAge:            maturePasswordAge,
		},
		{
			name:         "пароль уже использовался ранее",
			userID:       userID,
			token:        validToken,
			currentPass:  newPassword,
			newPass:      originalPassword,
			confirmation: originalPassword,
			httpStatus:   http.StatusBadRequest,
			passwordAge:  maturePasswordAge,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var allowedChangeTime time.Time
			if tt.passwordAge > 0 {
				targetUserID, ok := userIDLookup[tt.userID]
				s.Require().True(ok, "неизвестный пользователь %s", tt.userID)
				allowedChangeTime = setPasswordAge(targetUserID, tt.passwordAge)
			}

			payload := buildPayload(tt.currentPass, tt.newPass, tt.confirmation)

			req, err := http.NewRequest(
				http.MethodPatch,
				fmt.Sprintf("%s/api/v1/users/%s/update_password", s.testServer.Server.URL, tt.userID),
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

			var body []byte
			if tt.httpStatus == http.StatusOK || tt.verifyMinAgeMessage {
				body, err = io.ReadAll(resp.Body)
				assert.NoError(t, err)
			}

			if tt.httpStatus == http.StatusOK {
				var updatePasswordResponse UpdatePasswordResponse
				err = json.Unmarshal(body, &updatePasswordResponse)
				assert.NoError(t, err)
				assert.NotNil(t, updatePasswordResponse.Data)
				assert.Equal(t, userID, updatePasswordResponse.Data.ID)
				assert.Equal(t, userEmail, updatePasswordResponse.Data.Email)
			}

			if tt.verifyMinAgeMessage {
				s.Require().False(allowedChangeTime.IsZero(), "ожидаемое время смены пароля должно быть установлено")
				var updatePasswordError ErrorResponse
				err = json.Unmarshal(body, &updatePasswordError)
				assert.NoError(t, err)

				expectedMessage := fmt.Sprintf(
					"смена пароля возможна не чаще одного раза в %d часов. Изменение пароля будет доступно: %s",
					s.testServer.Cfg.Auth.MinPasswordAge,
					utils.FormatRuDate(allowedChangeTime),
				)
				assert.Equal(t, expectedMessage, updatePasswordError.Error)
			}

			if tt.expectPasswordUpdated {
				assertPasswordStatus := func(password string) int {
					loginReq, err := http.NewRequest(
						http.MethodPost,
						s.testServer.Server.URL+"/api/v1/login",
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

				refreshReq, err := http.NewRequest(
					http.MethodPost,
					s.testServer.Server.URL+"/api/v1/refresh_tokens",
					nil,
				)
				assert.NoError(t, err)
				refreshReq.Header.Set("X-Refresh-Token", tokenResp.RefreshToken)

				refreshClient := http.Client{}
				refreshResp, err := refreshClient.Do(refreshReq)
				assert.NoError(t, err)
				defer refreshResp.Body.Close()
				_, _ = io.ReadAll(refreshResp.Body)

				assert.Equal(t, http.StatusUnauthorized, refreshResp.StatusCode)
			}
		})
	}
}

func (s *UserServiceTestSuite) TestUpdateUserPassword_CanForceUserCanBeUpdatedByOtherUser() {
	t := s.T()

	registerUser := func(email, password string) (auth.TokenResponse, string) {
		req, err := http.NewRequest(
			http.MethodPost,
			s.testServer.Server.URL+"/api/v1/register",
			strings.NewReader(
				fmt.Sprintf(
					`{"email": "%s", "password": "%s", "passwordConfirmation": "%s"}`,
					email,
					password,
					password,
				),
			),
		)
		s.Require().NoError(err)
		req.Header.Set("Content-Type", "application/json")

		client := http.Client{}
		resp, err := client.Do(req)
		s.Require().NoError(err)
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		s.Require().NoError(err)

		var tokenResp auth.TokenResponse
		s.Require().NoError(json.Unmarshal(body, &tokenResp))

		userID, err := extractSubjectFromJWT(tokenResp.AccessToken)
		s.Require().NoError(err, "Ошибка получения subject из токена")

		return tokenResp, userID
	}

	adminEmail := "force_admin@test.com"
	adminPassword := "adminPass123"
	adminToken, _ := registerUser(adminEmail, adminPassword)

	targetEmail := "force_target_user@test.com"
	targetPassword := "targetPass123"
	_, targetID := registerUser(targetEmail, targetPassword)

	targetIDUint, err := strconv.ParseUint(targetID, 10, 64)
	assert.NoError(t, err)
	userIDValue := uint(targetIDUint)

	s.setForcePasswordUpdate(userIDValue, true)
	s.setLatestPasswordHistory(userIDValue, time.Now())

	newTargetPassword := "NewTargetPass456"
	payload := fmt.Sprintf(
		`{"currentPassword": "%s", "password": "%s", "passwordConfirmation": "%s"}`,
		targetPassword,
		newTargetPassword,
		newTargetPassword,
	)

	req, err := http.NewRequest(
		http.MethodPatch,
		fmt.Sprintf("%s/api/v1/users/%s/update_password", s.testServer.Server.URL, targetID),
		strings.NewReader(payload),
	)
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken.AccessToken)

	client := http.Client{}
	resp, err := client.Do(req)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	assert.NoError(t, err)

	var updatePasswordResponse UpdatePasswordResponse
	assert.NoError(t, json.Unmarshal(body, &updatePasswordResponse))
	assert.NotNil(t, updatePasswordResponse.Data)
	assert.Equal(t, targetID, updatePasswordResponse.Data.ID)
	assert.Equal(t, targetEmail, updatePasswordResponse.Data.Email)

	assertPasswordStatus := func(password string) int {
		loginReq, err := http.NewRequest(
			http.MethodPost,
			s.testServer.Server.URL+"/api/v1/login",
			strings.NewReader(
				fmt.Sprintf(`{"email": "%s", "password": "%s"}`, targetEmail, password),
			),
		)
		assert.NoError(t, err)
		loginReq.Header.Set("Content-Type", "application/json")

		loginResp, err := client.Do(loginReq)
		assert.NoError(t, err)
		defer loginResp.Body.Close()
		_, _ = io.ReadAll(loginResp.Body)

		return loginResp.StatusCode
	}

	assert.Equal(t, http.StatusOK, assertPasswordStatus(newTargetPassword))
	assert.Equal(t, http.StatusUnauthorized, assertPasswordStatus(targetPassword))
}

func (s *UserServiceTestSuite) TestUpdateUserPassword_ForceUpdateUserBypassesMinAge() {
	t := s.T()

	userEmail := "force_update_user@test.com"
	currentPassword := "initialPass123"
	newPassword := "ForcePass456"

	req, err := http.NewRequest(
		http.MethodPost,
		s.testServer.Server.URL+"/api/v1/register",
		strings.NewReader(
			fmt.Sprintf(
				`{"email": "%s", "password": "%s", "passwordConfirmation": "%s"}`,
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

	s.setForcePasswordUpdate(uint(userIDUint), true)

	payload := fmt.Sprintf(
		`{"currentPassword": "%s", "password": "%s", "passwordConfirmation": "%s"}`,
		currentPassword,
		newPassword,
		newPassword,
	)

	updateReq, err := http.NewRequest(
		http.MethodPatch,
		fmt.Sprintf("%s/api/v1/users/%s/update_password", s.testServer.Server.URL, userID),
		strings.NewReader(payload),
	)
	assert.NoError(t, err)
	updateReq.Header.Set("Content-Type", "application/json")
	updateReq.Header.Set("Authorization", "Bearer "+tokenResp.AccessToken)

	updateResp, err := client.Do(updateReq)
	assert.NoError(t, err)
	defer updateResp.Body.Close()

	assert.Equal(t, http.StatusOK, updateResp.StatusCode)

	loginStatus := func(password string) int {
		loginReq, err := http.NewRequest(
			http.MethodPost,
			s.testServer.Server.URL+"/api/v1/login",
			strings.NewReader(
				fmt.Sprintf(`{"email": "%s", "password": "%s"}`, userEmail, password),
			),
		)
		assert.NoError(t, err)
		loginReq.Header.Set("Content-Type", "application/json")

		loginResp, err := client.Do(loginReq)
		assert.NoError(t, err)
		defer loginResp.Body.Close()
		_, _ = io.ReadAll(loginResp.Body)

		return loginResp.StatusCode
	}

	assert.Equal(t, http.StatusOK, loginStatus(newPassword))
	assert.Equal(t, http.StatusUnauthorized, loginStatus(currentPassword))
}

func (s *UserServiceTestSuite) setLatestPasswordHistory(userID uint, createdAt time.Time) {
	s.T().Helper()

	var history models.PasswordHistory
	err := s.testServer.DatabaseClient.DB.
		Where("user_id = ?", userID).
		Order("created_at DESC, id DESC").
		First(&history).Error
	s.Require().NoError(err)

	history.CreatedAt = createdAt
	history.ExpiresAt = createdAt.Add(s.testServer.Cfg.Auth.MaxPasswordAge)
	s.Require().NoError(s.testServer.DatabaseClient.DB.Save(&history).Error)
}

func (s *UserServiceTestSuite) setForcePasswordUpdate(userID uint, enabled bool) {
	s.T().Helper()

	err := s.testServer.DatabaseClient.DB.
		Model(&models.User{}).
		Where("id = ?", userID).
		Update("can_force_update_password", enabled).Error
	s.Require().NoError(err)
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
