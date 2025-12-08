package user_test

import (
	"context"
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
	pkgerrors "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/errors"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/utils"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/feature"
	"gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/v1/auth"
)

type UpdateUserResponse struct {
	Data *UserDTO `json:"data,omitempty"`
}

type UpdatePasswordResponse struct {
	Data *UserDTO `json:"data,omitempty"`
}

type ErrorResponse struct {
	Error  string `json:"error,omitempty"`
	Type   string `json:"type,omitempty"`
	Status string `json:"status,omitempty"`
}

type UserDTO struct {
	ID                        json.Number `json:"id,omitempty"`
	Email                     string      `json:"email,omitempty"`
	CreatedAt                 string      `json:"createdAt,omitempty"`
	UpdatedAt                 string      `json:"updatedAt,omitempty"`
	PasswordChangeDueAt       string      `json:"passwordChangeDueAt,omitempty"`
	PasswordChangeAvailableAt string      `json:"passwordChangeAvailableAt,omitempty"`
	PasswordLastChangedAt     string      `json:"passwordLastChangedAt,omitempty"`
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
	userEmail := "test@test.com"
	initialPassword := "password"
	activatedPassword := "passwordActivated123"

	req, err := http.NewRequest(
		http.MethodPost,
		s.testServer.Server.URL+"/api/v1/register",
		strings.NewReader(
			fmt.Sprintf(
				`{"email": "%s", "password": "%s", "passwordConfirmation": "%s"}`,
				userEmail,
				initialPassword,
				initialPassword,
			),
		),
	)
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	client := http.Client{}
	resp, err := client.Do(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	defer resp.Body.Close()
	_, err = io.ReadAll(resp.Body)
	assert.NoError(t, err)

	registeredUser := s.findUserByEmail(userEmail)
	userID := strconv.FormatUint(uint64(registeredUser.ID), 10)

	s.activateUser(userEmail, initialPassword, activatedPassword)
	tokenResp := s.loginUser(userEmail, activatedPassword)
	validToken := "Bearer " + tokenResp.AccessToken

	tests := []struct {
		name       string
		email      string
		token      string
		httpStatus int
	}{
		{
			name:       "валидный payload",
			email:      "test123@test.com",
			token:      validToken,
			httpStatus: http.StatusOK,
		},
		{
			name:       "валидный текущий email",
			email:      "test@test.com",
			token:      validToken,
			httpStatus: http.StatusOK,
		},
		{
			name:       "неверный формат почты",
			email:      "testtest.com",
			token:      validToken,
			httpStatus: http.StatusBadRequest,
		},
		{
			name:       "пользователь не аутентифицирован",
			token:      "",
			email:      "test@test.com",
			httpStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err = http.NewRequest(
				http.MethodPatch,
				s.testServer.Server.URL+"/api/v1/users",
				strings.NewReader(
					fmt.Sprintf(`{"email": "%s"}`, tt.email),
				),
			)
			assert.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")
			if tt.token != "" {
				req.Header.Set("Authorization", tt.token)
			}

			client = http.Client{}
			resp, err := client.Do(req)
			assert.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, tt.httpStatus, resp.StatusCode)

			if tt.httpStatus == http.StatusOK {
				body, err := io.ReadAll(resp.Body)
				assert.NoError(t, err)

				var updateUserResponse UpdateUserResponse
				err = json.Unmarshal(body, &updateUserResponse)
				assert.NoError(t, err)
				assert.Equal(t, userID, updateUserResponse.Data.ID.String())
				assert.Equal(t, tt.email, updateUserResponse.Data.Email)
			}
		})
	}
}

func (s *UserServiceTestSuite) TestGetUser() {
	t := s.T()
	email := "get_user@test.com"
	password := "Password123!"
	activatedPassword := "Password456!"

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
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	client := http.Client{}
	resp, err := client.Do(req)
	assert.NoError(t, err)
	defer resp.Body.Close()
	_, err = io.ReadAll(resp.Body)
	assert.NoError(t, err)

	s.activateUser(email, password, activatedPassword)
	token := s.loginUser(email, activatedPassword)
	user := s.findUserByEmail(email)

	getReq, err := http.NewRequest(
		http.MethodGet,
		fmt.Sprintf("%s/api/v1/users/%d", s.testServer.Server.URL, user.ID),
		nil,
	)
	assert.NoError(t, err)
	getReq.Header.Set("Authorization", "Bearer "+token.AccessToken)

	resp, err = client.Do(getReq)
	assert.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	assert.NoError(t, err)

	var getUserResp UpdateUserResponse
	assert.NoError(t, json.Unmarshal(body, &getUserResp))
	s.Require().NotNil(getUserResp.Data)
	assert.Equal(t, strconv.FormatUint(uint64(user.ID), 10), getUserResp.Data.ID.String())
	assert.Equal(t, email, getUserResp.Data.Email)
	assert.NotEmpty(t, getUserResp.Data.PasswordChangeDueAt)
	assert.NotEmpty(t, getUserResp.Data.PasswordChangeAvailableAt)
	assert.NotEmpty(t, getUserResp.Data.PasswordLastChangedAt)

	otherEmail := "get_user_denied@test.com"
	otherPassword := "OtherPassword123!"
	otherActivated := "OtherPassword456!"

	req, err = http.NewRequest(
		http.MethodPost,
		s.testServer.Server.URL+"/api/v1/register",
		strings.NewReader(
			fmt.Sprintf(
				`{"email": "%s", "password": "%s", "passwordConfirmation": "%s"}`,
				otherEmail,
				otherPassword,
				otherPassword,
			),
		),
	)
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	resp, err = client.Do(req)
	assert.NoError(t, err)
	defer resp.Body.Close()
	_, err = io.ReadAll(resp.Body)
	assert.NoError(t, err)

	s.activateUser(otherEmail, otherPassword, otherActivated)
	otherUser := s.findUserByEmail(otherEmail)

	forbiddenReq, err := http.NewRequest(
		http.MethodGet,
		fmt.Sprintf("%s/api/v1/users/%d", s.testServer.Server.URL, otherUser.ID),
		nil,
	)
	assert.NoError(t, err)
	forbiddenReq.Header.Set("Authorization", "Bearer "+token.AccessToken)

	resp, err = client.Do(forbiddenReq)
	assert.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	body, err = io.ReadAll(resp.Body)
	assert.NoError(t, err)

	var otherUserResp UpdateUserResponse
	assert.NoError(t, json.Unmarshal(body, &otherUserResp))
	s.Require().NotNil(otherUserResp.Data)
	assert.Equal(t, strconv.FormatUint(uint64(otherUser.ID), 10), otherUserResp.Data.ID.String())
	assert.Equal(t, otherEmail, otherUserResp.Data.Email)
}

func (s *UserServiceTestSuite) TestUpdateUserPassword() {
	t := s.T()

	userEmail := "test_update_password@test.com"
	originalPassword := "password123"
	currentPassword := originalPassword
	activatedPassword := "password123_new"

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

	_, err = io.ReadAll(resp.Body)
	assert.NoError(t, err)

	registeredUser := s.findUserByEmail(userEmail)
	userID := strconv.FormatUint(uint64(registeredUser.ID), 10)
	userIDValue := uint(registeredUser.ID)

	s.activateUser(userEmail, originalPassword, activatedPassword)
	currentPassword = activatedPassword
	tokenResp := s.loginUser(userEmail, currentPassword)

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

	_, err = io.ReadAll(resp.Body)
	assert.NoError(t, err)

	anotherRegisteredUser := s.findUserByEmail(anotherUserEmail)
	anotherUserID := strconv.FormatUint(uint64(anotherRegisteredUser.ID), 10)
	anotherUserIDValue := uint(anotherRegisteredUser.ID)

	maturePasswordAge := 49 * time.Hour
	userLookup := map[string]struct {
		idStr string
		id    uint
	}{
		userEmail:        {idStr: userID, id: userIDValue},
		anotherUserEmail: {idStr: anotherUserID, id: anotherUserIDValue},
	}
	setPasswordAge := func(email string, age time.Duration) time.Time {
		meta, ok := userLookup[email]
		s.Require().True(ok, "unknown email %s", email)
		createdAt := time.Now().Add(-age)
		s.setLatestPasswordHistory(meta.id, createdAt)
		return createdAt.Add(s.testServer.Cfg.Auth.MinPasswordAge)
	}

	buildPayload := func(email, currentPass, newPass, confirmation string) string {
		return fmt.Sprintf(
			`{"email": "%s", "currentPassword": "%s", "password": "%s", "passwordConfirmation": "%s"}`,
			email,
			currentPass,
			newPass,
			confirmation,
		)
	}

	validToken := "Bearer " + tokenResp.AccessToken
	newPassword := "newPassword456"

	tests := []struct {
		name                   string
		email                  string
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
			email:        userEmail,
			token:        "",
			currentPass:  currentPassword,
			newPass:      newPassword,
			confirmation: newPassword,
			httpStatus:   http.StatusUnauthorized,
			passwordAge:  maturePasswordAge,
		},
		{
			name:         "другой id пользователя",
			email:        anotherUserEmail,
			token:        validToken,
			currentPass:  anotherUserPassword,
			newPass:      newPassword,
			confirmation: newPassword,
			httpStatus:   http.StatusForbidden,
			passwordAge:  maturePasswordAge,
		},
		{
			name:         "неверный текущий пароль",
			email:        userEmail,
			token:        validToken,
			currentPass:  "wrongpass123",
			newPass:      newPassword,
			confirmation: newPassword,
			httpStatus:   http.StatusUnauthorized,
			passwordAge:  maturePasswordAge,
		},
		{
			name:         "подтверждение пароля не совпадает",
			email:        userEmail,
			token:        validToken,
			currentPass:  currentPassword,
			newPass:      newPassword,
			confirmation: "anotherPassword789",
			httpStatus:   http.StatusBadRequest,
			passwordAge:  maturePasswordAge,
		},
		{
			name:                "минимальный срок действия пароля",
			email:               userEmail,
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
			email:                  userEmail,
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
			email:        userEmail,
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
				allowedChangeTime = setPasswordAge(tt.email, tt.passwordAge)
			}

			payload := buildPayload(tt.email, tt.currentPass, tt.newPass, tt.confirmation)

			req, err := http.NewRequest(
				http.MethodPatch,
				fmt.Sprintf("%s/api/v1/users/update_password", s.testServer.Server.URL),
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
				meta, ok := userLookup[tt.email]
				s.Require().True(ok, "неизвестный пользователь %s", tt.email)
				assert.Equal(t, meta.idStr, updatePasswordResponse.Data.ID.String())
				assert.Equal(t, tt.email, updatePasswordResponse.Data.Email)
			}

			if tt.verifyMinAgeMessage {
				s.Require().False(allowedChangeTime.IsZero(), "ожидаемое время смены пароля должно быть установлено")
				var updatePasswordError ErrorResponse
				err = json.Unmarshal(body, &updatePasswordError)
				assert.NoError(t, err)

				expectedMessage := fmt.Sprintf(
					"смена пароля возможна не чаще одного раза в %d часов. Изменение пароля будет доступно: %s",
					int(s.testServer.Cfg.Auth.MinPasswordAge.Hours()),
					utils.FormatRuDate(allowedChangeTime),
				)
				assert.Equal(t, expectedMessage, updatePasswordError.Error)
				assert.Equal(t, pkgerrors.ErrorTypeChangePassword, updatePasswordError.Type)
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

	adminEmail := "force_admin@test.com"
	adminPassword := "adminPass123"
	adminActivatedPassword := "adminPass456"

	req, err := http.NewRequest(
		http.MethodPost,
		s.testServer.Server.URL+"/api/v1/register",
		strings.NewReader(
			fmt.Sprintf(
				`{"email": "%s", "password": "%s", "passwordConfirmation": "%s"}`,
				adminEmail,
				adminPassword,
				adminPassword,
			),
		),
	)
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	client := http.Client{}
	resp, err := client.Do(req)
	assert.NoError(t, err)
	defer resp.Body.Close()
	_, err = io.ReadAll(resp.Body)
	assert.NoError(t, err)

	s.activateUser(adminEmail, adminPassword, adminActivatedPassword)
	adminToken := s.loginUser(adminEmail, adminActivatedPassword)

	targetEmail := "force_target_user@test.com"
	targetPassword := "targetPass123"
	req, err = http.NewRequest(
		http.MethodPost,
		s.testServer.Server.URL+"/api/v1/register",
		strings.NewReader(
			fmt.Sprintf(
				`{"email": "%s", "password": "%s", "passwordConfirmation": "%s"}`,
				targetEmail,
				targetPassword,
				targetPassword,
			),
		),
	)
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	resp, err = client.Do(req)
	assert.NoError(t, err)
	defer resp.Body.Close()
	_, err = io.ReadAll(resp.Body)
	assert.NoError(t, err)

	targetUser := s.findUserByEmail(targetEmail)
	targetID := strconv.FormatUint(uint64(targetUser.ID), 10)
	userIDValue := uint(targetUser.ID)

	targetActivatedPassword := "targetPass456"
	s.activateUser(targetEmail, targetPassword, targetActivatedPassword)

	s.setForcePasswordUpdate(userIDValue, true)
	refreshedTarget := s.findUserByEmail(targetEmail)
	s.Require().True(refreshedTarget.CanForceUpdatePassword, "force flag must be set for target user")
	s.setLatestPasswordHistory(userIDValue, time.Now())

	newTargetPassword := "NewTargetPass456"
	payload := fmt.Sprintf(
		`{"email": "%s", "currentPassword": "%s", "password": "%s", "passwordConfirmation": "%s"}`,
		targetEmail,
		targetActivatedPassword,
		newTargetPassword,
		newTargetPassword,
	)

	req, err = http.NewRequest(
		http.MethodPatch,
		fmt.Sprintf("%s/api/v1/users/update_password", s.testServer.Server.URL),
		strings.NewReader(payload),
	)
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken.AccessToken)

	client = http.Client{}
	resp, err = client.Do(req)
	assert.NoError(t, err)
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	assert.NoError(t, err)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected status %d body: %s", resp.StatusCode, body)
	}

	var updatePasswordResponse UpdatePasswordResponse
	assert.NoError(t, json.Unmarshal(body, &updatePasswordResponse))
	assert.NotNil(t, updatePasswordResponse.Data)
	assert.Equal(t, targetID, updatePasswordResponse.Data.ID.String())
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
	assert.Equal(t, http.StatusUnauthorized, assertPasswordStatus(targetActivatedPassword))
}

func (s *UserServiceTestSuite) TestUpdateUserPassword_ForceUpdateUserBypassesMinAge() {
	t := s.T()

	userEmail := "force_update_user@test.com"
	originalPassword := "initialPass123"
	currentPassword := originalPassword
	activatedPassword := "initialPass123_force"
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

	_, err = io.ReadAll(resp.Body)
	assert.NoError(t, err)

	registeredUser := s.findUserByEmail(userEmail)

	s.activateUser(userEmail, originalPassword, activatedPassword)
	currentPassword = activatedPassword
	tokenResp := s.loginUser(userEmail, currentPassword)

	s.setForcePasswordUpdate(uint(registeredUser.ID), true)

	payload := fmt.Sprintf(
		`{"email": "%s", "currentPassword": "%s", "password": "%s", "passwordConfirmation": "%s"}`,
		userEmail,
		currentPassword,
		newPassword,
		newPassword,
	)

	updateReq, err := http.NewRequest(
		http.MethodPatch,
		fmt.Sprintf("%s/api/v1/users/update_password", s.testServer.Server.URL),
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

func (s *UserServiceTestSuite) TestActivateUser() {
	t := s.T()

	type testCase struct {
		name              string
		registerPassword  string
		currentPassword   string
		newPassword       string
		confirmation      string
		setup             func(email string, registerPassword string)
		expectedHTTPCode  int
		expectedErrorText string
		expectedErrorType string
	}

	tests := []testCase{
		{
			name:             "успешная активация",
			registerPassword: "activatePass123",
			currentPassword:  "activatePass123",
			newPassword:      "activatePass456",
			confirmation:     "activatePass456",
			expectedHTTPCode: http.StatusOK,
		},
		{
			name:              "неверный текущий пароль",
			registerPassword:  "activatePass444",
			currentPassword:   "wrongPass",
			newPassword:       "activatePass789",
			confirmation:      "activatePass789",
			expectedHTTPCode:  http.StatusUnauthorized,
			expectedErrorText: "неверный email или пароль",
			expectedErrorType: pkgerrors.ErrorTypeAuth,
		},
		{
			name:              "подтверждение не совпадает",
			registerPassword:  "activatePass321",
			currentPassword:   "activatePass321",
			newPassword:       "activatePass654",
			confirmation:      "mismatch",
			expectedHTTPCode:  http.StatusBadRequest,
			expectedErrorText: "пароли не совпадают",
			expectedErrorType: pkgerrors.ErrorTypeAuth,
		},
		{
			name:             "повторная активация недоступна",
			registerPassword: "activatePass111",
			currentPassword:  "activatePass999",
			newPassword:      "activatePass222",
			confirmation:     "activatePass222",
			setup: func(email string, registerPassword string) {
				s.activateUser(email, registerPassword, "activatePass999")
			},
			expectedHTTPCode:  http.StatusBadRequest,
			expectedErrorText: "пользователь уже активирован",
			expectedErrorType: pkgerrors.ErrorTypeAuth,
		},
		{
			name:              "нельзя использовать последний пароль",
			registerPassword:  "activatePass333",
			currentPassword:   "activatePass333",
			newPassword:       "activatePass333",
			confirmation:      "activatePass333",
			expectedHTTPCode:  http.StatusBadRequest,
			expectedErrorText: "нельзя использовать последние пароли",
			expectedErrorType: pkgerrors.ErrorTypeChangePassword,
		},
		{
			name:             "активация разрешена за 2 дня до истечения",
			registerPassword: "activatePassDueSoon",
			currentPassword:  "activatePassDueSoonInit",
			newPassword:      "activatePassDueSoon2",
			confirmation:     "activatePassDueSoon2",
			setup: func(email string, registerPassword string) {
				s.activateUser(email, registerPassword, "activatePassDueSoonInit")
				dueAt := time.Now().Add(24 * time.Hour)
				_ = s.testServer.DatabaseClient.DB.
					Model(&models.User{}).
					Where("email = ?", email).
					Update("password_change_due_at", dueAt).Error
			},
			expectedHTTPCode: http.StatusOK,
		},
	}

	for idx, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			email := fmt.Sprintf("activate_user_%d@test.com", idx)
			registerReq, err := http.NewRequest(
				http.MethodPost,
				s.testServer.Server.URL+"/api/v1/register",
				strings.NewReader(
					fmt.Sprintf(
						`{"email": "%s", "password": "%s", "passwordConfirmation": "%s"}`,
						email,
						tt.registerPassword,
						tt.registerPassword,
					),
				),
			)
			assert.NoError(t, err)
			registerReq.Header.Set("Content-Type", "application/json")

			client := http.Client{}
			registerResp, err := client.Do(registerReq)
			assert.NoError(t, err)
			assert.Equal(t, http.StatusOK, registerResp.StatusCode)
			_, err = io.ReadAll(registerResp.Body)
			assert.NoError(t, err)
			registerResp.Body.Close()

			user := s.findUserByEmail(email)
			userID := strconv.FormatUint(uint64(user.ID), 10)

			if tt.setup != nil {
				tt.setup(email, tt.registerPassword)
			}

			payload := fmt.Sprintf(
				`{"email": "%s", "currentPassword": "%s", "password": "%s", "passwordConfirmation": "%s"}`,
				email,
				tt.currentPassword,
				tt.newPassword,
				tt.confirmation,
			)

			req, err := http.NewRequest(
				http.MethodPost,
				fmt.Sprintf("%s/api/v1/users/activate", s.testServer.Server.URL),
				strings.NewReader(payload),
			)
			assert.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")

			resp, err := client.Do(req)
			assert.NoError(t, err)

			body, err := io.ReadAll(resp.Body)
			assert.NoError(t, err)
			resp.Body.Close()
			if tt.expectedHTTPCode != resp.StatusCode {
				var errResp ErrorResponse
				_ = json.Unmarshal(body, &errResp)
				t.Fatalf("unexpected status %d error: %s type: %s body: %s", resp.StatusCode, errResp.Error, errResp.Type, string(body))
			}

			if tt.expectedHTTPCode == http.StatusOK {
				var activationResp UpdatePasswordResponse
				assert.NoError(t, json.Unmarshal(body, &activationResp))
				assert.NotNil(t, activationResp.Data)
				assert.Equal(t, userID, activationResp.Data.ID.String())

				loginResp := s.loginUser(email, tt.newPassword)
				assert.NotEmpty(t, loginResp.AccessToken)
			} else {
				var errResp ErrorResponse
				assert.NoError(t, json.Unmarshal(body, &errResp))
				assert.Equal(t, tt.expectedErrorText, errResp.Error)
				if tt.expectedErrorType != "" {
					assert.Equal(t, tt.expectedErrorType, errResp.Type)
				}
			}
		})
	}
}

func (s *UserServiceTestSuite) TestActivateUser_AllowsExpiredActiveUser() {
	t := s.T()

	email := "expired_active_user@test.com"
	initialPassword := "password123"
	firstActivated := "password456"
	secondActivated := "password789"

	req, err := http.NewRequest(
		http.MethodPost,
		s.testServer.Server.URL+"/api/v1/register",
		strings.NewReader(
			fmt.Sprintf(
				`{"email": "%s", "password": "%s", "passwordConfirmation": "%s"}`,
				email,
				initialPassword,
				initialPassword,
			),
		),
	)
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	assert.NoError(t, err)
	defer resp.Body.Close()
	_, err = io.ReadAll(resp.Body)
	assert.NoError(t, err)

	s.activateUser(email, initialPassword, firstActivated)

	user := s.findUserByEmail(email)
	s.expireLatestPassword(user.ID, time.Now().Add(-time.Hour))

	payload := fmt.Sprintf(
		`{"email": "%s", "currentPassword": "%s", "password": "%s", "passwordConfirmation": "%s"}`,
		email,
		firstActivated,
		secondActivated,
		secondActivated,
	)

	req, err = http.NewRequest(
		http.MethodPost,
		s.testServer.Server.URL+"/api/v1/users/activate",
		strings.NewReader(payload),
	)
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	client := http.Client{}
	resp, err = client.Do(req)
	assert.NoError(t, err)
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode, string(body))

	var activationResp UpdatePasswordResponse
	assert.NoError(t, json.Unmarshal(body, &activationResp))
	assert.Equal(t, email, activationResp.Data.Email)

	loginResp := s.loginUser(email, secondActivated)
	assert.NotEmpty(t, loginResp.AccessToken)
}

func (s *UserServiceTestSuite) TestProtectedRoutesRequireActiveUser() {
	t := s.T()

	userEmail := "inactive_user@test.com"
	originalPassword := "inactivePass123"
	activatedPassword := "inactivePass456"

	req, err := http.NewRequest(
		http.MethodPost,
		s.testServer.Server.URL+"/api/v1/register",
		strings.NewReader(
			fmt.Sprintf(
				`{"email": "%s", "password": "%s", "passwordConfirmation": "%s"}`,
				userEmail,
				originalPassword,
				originalPassword,
			),
		),
	)
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	client := http.Client{}
	resp, err := client.Do(req)
	assert.NoError(t, err)
	defer resp.Body.Close()
	_, err = io.ReadAll(resp.Body)
	assert.NoError(t, err)

	user := s.findUserByEmail(userEmail)

	s.activateUser(userEmail, originalPassword, activatedPassword)
	tokenResp := s.loginUser(userEmail, activatedPassword)
	s.setUserActive(uint(user.ID), false)
	updateEmail := "inactive_user_updated@test.com"

	updateReq, err := http.NewRequest(
		http.MethodPatch,
		fmt.Sprintf("%s/api/v1/users", s.testServer.Server.URL),
		strings.NewReader(fmt.Sprintf(`{"email": "%s"}`, updateEmail)),
	)
	assert.NoError(t, err)
	updateReq.Header.Set("Content-Type", "application/json")
	updateReq.Header.Set("Authorization", "Bearer "+tokenResp.AccessToken)

	updateResp, err := client.Do(updateReq)
	assert.NoError(t, err)

	assert.Equal(t, http.StatusForbidden, updateResp.StatusCode)
	body, err := io.ReadAll(updateResp.Body)
	assert.NoError(t, err)
	updateResp.Body.Close()

	var errResp ErrorResponse
	assert.NoError(t, json.Unmarshal(body, &errResp))
	assert.Equal(t, models.ErrUserIsNotActivated.Error(), errResp.Error)
	assert.Equal(t, pkgerrors.ErrorTypeChangePassword, errResp.Type)

	s.setUserActive(uint(user.ID), true)
	tokenResp = s.loginUser(userEmail, activatedPassword)

	updateReq, err = http.NewRequest(
		http.MethodPatch,
		fmt.Sprintf("%s/api/v1/users", s.testServer.Server.URL),
		strings.NewReader(fmt.Sprintf(`{"email": "%s"}`, updateEmail)),
	)
	assert.NoError(t, err)
	updateReq.Header.Set("Content-Type", "application/json")
	updateReq.Header.Set("Authorization", "Bearer "+tokenResp.AccessToken)

	updateResp, err = client.Do(updateReq)
	assert.NoError(t, err)

	body, err = io.ReadAll(updateResp.Body)
	assert.NoError(t, err)
	updateResp.Body.Close()

	if updateResp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected status %d body: %s", updateResp.StatusCode, body)
	}

	var updateUserResponse UpdateUserResponse
	assert.NoError(t, json.Unmarshal(body, &updateUserResponse))
	assert.Equal(t, updateEmail, updateUserResponse.Data.Email)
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

	updates := map[string]any{
		"password_last_changed_at":     createdAt,
		"password_change_available_at": createdAt.Add(s.testServer.Cfg.Auth.MinPasswordAge),
		"password_change_due_at":       history.ExpiresAt,
	}
	s.Require().NoError(
		s.testServer.DatabaseClient.DB.Model(&models.User{}).
			Where("id = ?", userID).
			Updates(updates).Error,
	)
}

func (s *UserServiceTestSuite) setForcePasswordUpdate(userID uint, enabled bool) {
	s.T().Helper()

	err := s.testServer.DatabaseClient.DB.
		Model(&models.User{}).
		Where("id = ?", userID).
		Update("can_force_update_password", enabled).Error
	s.Require().NoError(err)
}

func (s *UserServiceTestSuite) setUserActive(userID uint, active bool) {
	s.T().Helper()

	err := s.testServer.DatabaseClient.DB.
		Model(&models.User{}).
		Where("id = ?", userID).
		Update("is_active", active).Error
	s.Require().NoError(err)
}

func (s *UserServiceTestSuite) expireLatestPassword(userID uint, expiresAt time.Time) {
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

func (s *UserServiceTestSuite) loginUser(email, password string) auth.TokenResponse {
	s.T().Helper()

	req, err := http.NewRequest(
		http.MethodPost,
		s.testServer.Server.URL+"/api/v1/login",
		strings.NewReader(
			fmt.Sprintf(`{"email": "%s", "password": "%s"}`, email, password),
		),
	)
	s.Require().NoError(err)
	req.Header.Set("Content-Type", "application/json")

	client := http.Client{}
	resp, err := client.Do(req)
	s.Require().NoError(err)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		s.Require().FailNowf("activateUser failed", "status=%d body=%s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	s.Require().NoError(err)

	var tokenResp auth.TokenResponse
	s.Require().NoError(json.Unmarshal(body, &tokenResp))

	return tokenResp
}

func (s *UserServiceTestSuite) activateUser(email, currentPassword, newPassword string) UpdatePasswordResponse {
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

	client := http.Client{}
	resp, err := client.Do(req)
	s.Require().NoError(err)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		s.Require().FailNowf("activateUser failed", "status=%d body=%s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	s.Require().NoError(err)

	var activationResp UpdatePasswordResponse
	s.Require().NoError(json.Unmarshal(body, &activationResp))

	return activationResp
}

func (s *UserServiceTestSuite) findUserByEmail(email string) *models.User {
	s.T().Helper()
	user, err := s.testServer.RepositoryManager.UserRepo.FindByEmail(context.Background(), email)
	s.Require().NoError(err)
	return user
}
