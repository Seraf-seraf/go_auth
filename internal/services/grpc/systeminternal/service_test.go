package systeminternal_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/feature"
	"golang.org/x/crypto/bcrypt"
)

type issueClientTokenResponse struct {
	AccessToken string `json:"accessToken"`
}

type tokenResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

type revokeAllSessionsResponse struct {
	Message string `json:"message"`
	Status  string `json:"status"`
}

func TestSystemInternalService_IssueClientTokenAndTokens(t *testing.T) {
	server := feature.NewTestServer(t)
	t.Cleanup(server.Server.Close)

	ctx := context.Background()
	secret := "secret-key"
	hash, err := bcrypt.GenerateFromPassword([]byte(secret), bcrypt.DefaultCost)
	require.NoError(t, err)

	client := &models.SystemClient{
		Name:             "laravel",
		ClientID:         "laravel-app",
		ClientSecretHash: string(hash),
		IsActive:         true,
	}
	require.NoError(t, server.DatabaseClient.DB.WithContext(ctx).Create(client).Error)

	body := []byte(fmt.Sprintf(`{"clientId":"%s","clientSecret":"%s"}`, client.ClientID, secret))
	resp, err := http.Post(server.Server.URL+"/internal/v1/system/client_tokens", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var clientTokenResp issueClientTokenResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&clientTokenResp))
	require.NotEmpty(t, clientTokenResp.AccessToken)

	user := &models.User{Email: "system@test.com", Password: "hashed", IsActive: true}
	savedUser, err := server.RepositoryManager.UserRepo.CreateUser(ctx, user)
	require.NoError(t, err)

	tokensReq := []byte(fmt.Sprintf(`{"userId": %d}`, savedUser.ID))
	req, err := http.NewRequest(http.MethodPost, server.Server.URL+"/internal/v1/system/tokens", bytes.NewReader(tokensReq))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+clientTokenResp.AccessToken)

	tokensResp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer tokensResp.Body.Close()
	assert.Equal(t, http.StatusOK, tokensResp.StatusCode)

	var issued tokenResponse
	require.NoError(t, json.NewDecoder(tokensResp.Body).Decode(&issued))
	assert.NotEmpty(t, issued.AccessToken)
	assert.NotEmpty(t, issued.RefreshToken)
}

func TestSystemInternalService_RevokeAllSessions(t *testing.T) {
	server := feature.NewTestServer(t)
	t.Cleanup(server.Server.Close)

	ctx := context.Background()
	baseURL := server.Server.URL

	type testCase struct {
		name       string
		build      func(t *testing.T, idx int) (*http.Request, func(t *testing.T, resp *http.Response))
		wantStatus int
	}

	tests := []testCase{
		{
			name: "Успешное завершение сессий пользователя",
			build: func(t *testing.T, idx int) (*http.Request, func(t *testing.T, resp *http.Response)) {
				secret := "secret-key"
				clientID := fmt.Sprintf("logout-app-%d", idx)
				createSystemClient(t, server, ctx, clientID, secret, true)
				clientToken := issueClientToken(t, baseURL, clientID, secret)

				email := fmt.Sprintf("logout_user_%d@test.com", idx)
				initialPassword := "LogoutInit123!"
				activePassword := "LogoutActive123!"
				user, tokens := createActiveUserWithTokens(t, baseURL, server, email, initialPassword, activePassword)

				_, err := server.RepositoryManager.RefreshTokenRepo.FindRefreshToken(ctx, tokens.RefreshToken)
				require.NoError(t, err)

				req := newRevokeAllSessionsRequest(t, baseURL, uint64(user.ID), bearerHeader(clientToken))
				verify := func(t *testing.T, resp *http.Response) {
					var payload revokeAllSessionsResponse
					require.NoError(t, json.NewDecoder(resp.Body).Decode(&payload))
					assert.Equal(t, "ok", payload.Status)
					assert.NotEmpty(t, payload.Message)

					_, err := server.RepositoryManager.RefreshTokenRepo.FindRefreshToken(ctx, tokens.RefreshToken)
					require.ErrorIs(t, err, models.ErrRefreshTokenNotFound)

					refreshReq, err := http.NewRequest(http.MethodPost, baseURL+"/api/v1/refresh_tokens", nil)
					require.NoError(t, err)
					refreshReq.Header.Set("X-Refresh-Token", tokens.RefreshToken)

					refreshResp, err := http.DefaultClient.Do(refreshReq)
					require.NoError(t, err)
					defer refreshResp.Body.Close()

					assert.Equal(t, http.StatusUnauthorized, refreshResp.StatusCode)
				}

				return req, verify
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "Пользователь без активных сессий",
			build: func(t *testing.T, idx int) (*http.Request, func(t *testing.T, resp *http.Response)) {
				secret := "secret-key"
				clientID := fmt.Sprintf("nosessions-app-%d", idx)
				createSystemClient(t, server, ctx, clientID, secret, true)
				clientToken := issueClientToken(t, baseURL, clientID, secret)

				email := fmt.Sprintf("no_sessions_%d@test.com", idx)
				initialPassword := "NoSessions123!"
				activePassword := "NoSessionsActive123!"
				user := createActiveUser(t, baseURL, server, email, initialPassword, activePassword)

				req := newRevokeAllSessionsRequest(t, baseURL, uint64(user.ID), bearerHeader(clientToken))
				verify := func(t *testing.T, resp *http.Response) {
					var payload revokeAllSessionsResponse
					require.NoError(t, json.NewDecoder(resp.Body).Decode(&payload))
					assert.Equal(t, "ok", payload.Status)
				}

				return req, verify
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "Отсутствует токен клиента",
			build: func(t *testing.T, idx int) (*http.Request, func(t *testing.T, resp *http.Response)) {
				req := newRevokeAllSessionsRequest(t, baseURL, 1, "")
				return req, nil
			},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name: "Невалидный токен клиента",
			build: func(t *testing.T, idx int) (*http.Request, func(t *testing.T, resp *http.Response)) {
				req := newRevokeAllSessionsRequest(t, baseURL, 1, bearerHeader("invalid"))
				return req, nil
			},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name: "Неверный префикс Authorization",
			build: func(t *testing.T, idx int) (*http.Request, func(t *testing.T, resp *http.Response)) {
				secret := "secret-key"
				clientID := fmt.Sprintf("prefix-app-%d", idx)
				createSystemClient(t, server, ctx, clientID, secret, true)
				clientToken := issueClientToken(t, baseURL, clientID, secret)

				req := newRevokeAllSessionsRequest(t, baseURL, 1, "Token "+clientToken)
				return req, nil
			},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name: "Неверный тип токена клиента",
			build: func(t *testing.T, idx int) (*http.Request, func(t *testing.T, resp *http.Response)) {
				email := fmt.Sprintf("user_token_%d@test.com", idx)
				initialPassword := "UserToken123!"
				activePassword := "UserTokenActive123!"
				_, tokens := createActiveUserWithTokens(t, baseURL, server, email, initialPassword, activePassword)

				req := newRevokeAllSessionsRequest(t, baseURL, 1, bearerHeader(tokens.AccessToken))
				return req, nil
			},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name: "Клиент неактивен",
			build: func(t *testing.T, idx int) (*http.Request, func(t *testing.T, resp *http.Response)) {
				secret := "secret-key"
				clientID := fmt.Sprintf("inactive-app-%d", idx)
				client := createSystemClient(t, server, ctx, clientID, secret, true)
				clientToken := issueClientToken(t, baseURL, clientID, secret)

				require.NoError(t, server.DatabaseClient.DB.WithContext(ctx).
					Model(client).
					Update("is_active", false).
					Error,
				)

				req := newRevokeAllSessionsRequest(t, baseURL, 1, bearerHeader(clientToken))
				return req, nil
			},
			wantStatus: http.StatusForbidden,
		},
		{
			name: "Клиент не найден",
			build: func(t *testing.T, idx int) (*http.Request, func(t *testing.T, resp *http.Response)) {
				secret := "secret-key"
				clientID := fmt.Sprintf("missing-client-%d", idx)
				client := createSystemClient(t, server, ctx, clientID, secret, true)
				clientToken := issueClientToken(t, baseURL, clientID, secret)

				require.NoError(t, server.DatabaseClient.DB.WithContext(ctx).Delete(client).Error)

				req := newRevokeAllSessionsRequest(t, baseURL, 1, bearerHeader(clientToken))
				return req, nil
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "Пользователь не найден",
			build: func(t *testing.T, idx int) (*http.Request, func(t *testing.T, resp *http.Response)) {
				secret := "secret-key"
				clientID := fmt.Sprintf("notfound-app-%d", idx)
				createSystemClient(t, server, ctx, clientID, secret, true)
				clientToken := issueClientToken(t, baseURL, clientID, secret)

				req := newRevokeAllSessionsRequest(t, baseURL, 1_000_000, bearerHeader(clientToken))
				return req, nil
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "Некорректный идентификатор пользователя",
			build: func(t *testing.T, idx int) (*http.Request, func(t *testing.T, resp *http.Response)) {
				req := newRevokeAllSessionsRequest(t, baseURL, 0, "")
				return req, nil
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "Некорректное тело запроса",
			build: func(t *testing.T, idx int) (*http.Request, func(t *testing.T, resp *http.Response)) {
				req, err := http.NewRequest(http.MethodPost, baseURL+"/internal/v1/system/users/logout", bytes.NewReader([]byte("{")))
				require.NoError(t, err)
				req.Header.Set("Content-Type", "application/json")
				return req, nil
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for i, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			req, verify := tt.build(t, i)
			resp, err := http.DefaultClient.Do(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, tt.wantStatus, resp.StatusCode)

			if verify != nil {
				verify(t, resp)
			}
		})
	}
}

func TestSystemInternalService_AdminRoleLifecycleAndForcePasswordChange(t *testing.T) {
	server := feature.NewTestServer(t)
	t.Cleanup(server.Server.Close)

	ctx := context.Background()
	secret := "secret-key"
	hash, err := bcrypt.GenerateFromPassword([]byte(secret), bcrypt.DefaultCost)
	require.NoError(t, err)

	client := &models.SystemClient{
		Name:             "admin-client",
		ClientID:         "admin-app",
		ClientSecretHash: string(hash),
		IsActive:         true,
	}
	require.NoError(t, server.DatabaseClient.DB.WithContext(ctx).Create(client).Error)

	clientToken := issueClientToken(t, server.Server.URL, client.ClientID, secret)

	adminEmail := "admin@test.com"
	adminInitialPassword := "AdminInit123!"
	adminPassword := "AdminPass123!"
	registerUser(t, server.Server.URL, adminEmail, adminInitialPassword)
	activateUser(t, server.Server.URL, adminEmail, adminInitialPassword, adminPassword)
	admin, err := server.RepositoryManager.UserRepo.FindByEmail(context.Background(), adminEmail)
	require.NoError(t, err)

	grantAdmin(t, server.Server.URL, clientToken, admin.ID)
	granted, err := server.RepositoryManager.UserRepo.FindByEmail(context.Background(), adminEmail)
	require.NoError(t, err)
	assert.True(t, granted.CanForceUpdatePassword)

	adminTokens := loginUser(t, server.Server.URL, adminEmail, adminPassword)

	targetEmail := "force_target@test.com"
	targetPassword := "TargetPass123!"
	targetActivated := "TargetActive456!"

	registerUser(t, server.Server.URL, targetEmail, targetPassword)
	activateUser(t, server.Server.URL, targetEmail, targetPassword, targetActivated)

	targetTokens := loginUser(t, server.Server.URL, targetEmail, targetActivated)

	tooSoonPayload := fmt.Sprintf(
		`{"email":"%s","currentPassword":"%s","password":"TooSoon789!","passwordConfirmation":"TooSoon789!"}`,
		targetEmail,
		targetActivated,
	)
	req, err := http.NewRequest(http.MethodPatch, server.Server.URL+"/api/v1/users/update_password", bytes.NewReader([]byte(tooSoonPayload)))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+targetTokens.AccessToken)

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)

	forcedPayload := fmt.Sprintf(
		`{"email":"%s","currentPassword":"ignored123","password":"AdminSets789!","passwordConfirmation":"AdminSets789!"}`,
		targetEmail,
	)
	reqAdmin, err := http.NewRequest(http.MethodPatch, server.Server.URL+"/api/v1/users/update_password", bytes.NewReader([]byte(forcedPayload)))
	require.NoError(t, err)
	reqAdmin.Header.Set("Content-Type", "application/json")
	reqAdmin.Header.Set("Authorization", "Bearer "+adminTokens.AccessToken)

	adminResp, err := http.DefaultClient.Do(reqAdmin)
	require.NoError(t, err)
	defer adminResp.Body.Close()
	assert.Equal(t, http.StatusOK, adminResp.StatusCode)

	assert.Equal(t, http.StatusOK, attemptLoginStatus(t, server.Server.URL, targetEmail, "AdminSets789!"))
	assert.Equal(t, http.StatusUnauthorized, attemptLoginStatus(t, server.Server.URL, targetEmail, targetActivated))

	revokeAdmin(t, server.Server.URL, clientToken, admin.ID)
	revoked, err := server.RepositoryManager.UserRepo.FindByEmail(context.Background(), adminEmail)
	require.NoError(t, err)
	assert.False(t, revoked.CanForceUpdatePassword)
}

func issueClientToken(t *testing.T, baseURL, clientID, secret string) string {
	t.Helper()

	body := []byte(fmt.Sprintf(`{"clientId":"%s","clientSecret":"%s"}`, clientID, secret))
	resp, err := http.Post(baseURL+"/internal/v1/system/client_tokens", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var clientTokenResp issueClientTokenResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&clientTokenResp))
	require.NotEmpty(t, clientTokenResp.AccessToken)
	return clientTokenResp.AccessToken
}

func createSystemClient(t *testing.T, server *feature.TestServer, ctx context.Context, clientID, secret string, active bool) *models.SystemClient {
	t.Helper()

	hash, err := bcrypt.GenerateFromPassword([]byte(secret), bcrypt.DefaultCost)
	require.NoError(t, err)

	client := &models.SystemClient{
		Name:             clientID,
		ClientID:         clientID,
		ClientSecretHash: string(hash),
		IsActive:         active,
	}

	require.NoError(t, server.DatabaseClient.DB.WithContext(ctx).Create(client).Error)
	return client
}

func createActiveUserWithTokens(t *testing.T, baseURL string, server *feature.TestServer, email, initialPassword, activePassword string) (*models.User, tokenResponse) {
	t.Helper()

	registerUser(t, baseURL, email, initialPassword)
	activateUser(t, baseURL, email, initialPassword, activePassword)
	tokens := loginUser(t, baseURL, email, activePassword)

	user, err := server.RepositoryManager.UserRepo.FindByEmail(context.Background(), email)
	require.NoError(t, err)
	return user, tokens
}

func createActiveUser(t *testing.T, baseURL string, server *feature.TestServer, email, initialPassword, activePassword string) *models.User {
	t.Helper()

	registerUser(t, baseURL, email, initialPassword)
	activateUser(t, baseURL, email, initialPassword, activePassword)

	user, err := server.RepositoryManager.UserRepo.FindByEmail(context.Background(), email)
	require.NoError(t, err)
	return user
}

func newRevokeAllSessionsRequest(t *testing.T, baseURL string, userID uint64, authHeader string) *http.Request {
	t.Helper()

	body := []byte(fmt.Sprintf(`{"id": %d}`, userID))
	req, err := http.NewRequest(http.MethodPost, baseURL+"/internal/v1/system/users/logout", bytes.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}

	return req
}

func bearerHeader(token string) string {
	return "Bearer " + token
}

func registerUser(t *testing.T, baseURL, email, password string) {
	t.Helper()

	body := []byte(fmt.Sprintf(`{"email":"%s","password":"%s","passwordConfirmation":"%s"}`, email, password, password))
	resp, err := http.Post(baseURL+"/api/v1/register", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	io.ReadAll(resp.Body)
}

func activateUser(t *testing.T, baseURL, email, currentPass, newPass string) {
	t.Helper()

	body := []byte(fmt.Sprintf(
		`{"email":"%s","currentPassword":"%s","password":"%s","passwordConfirmation":"%s"}`,
		email,
		currentPass,
		newPass,
		newPass,
	))

	req, err := http.NewRequest(http.MethodPost, baseURL+"/api/v1/users/activate", bytes.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
}

func loginUser(t *testing.T, baseURL, email, password string) tokenResponse {
	t.Helper()

	body := []byte(fmt.Sprintf(`{"email":"%s","password":"%s"}`, email, password))
	resp, err := http.Post(baseURL+"/api/v1/login", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var tokens tokenResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&tokens))
	return tokens
}

func attemptLoginStatus(t *testing.T, baseURL, email, password string) int {
	t.Helper()
	body := []byte(fmt.Sprintf(`{"email":"%s","password":"%s"}`, email, password))
	resp, err := http.Post(baseURL+"/api/v1/login", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()
	io.ReadAll(resp.Body)
	return resp.StatusCode
}

func grantAdmin(t *testing.T, baseURL, clientToken string, userID uint) {
	t.Helper()
	body := []byte(fmt.Sprintf(`{"userId": %d}`, userID))
	req, err := http.NewRequest(http.MethodPost, baseURL+"/internal/v1/system/admins/grant", bytes.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+clientToken)

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
}

func revokeAdmin(t *testing.T, baseURL, clientToken string, userID uint) {
	t.Helper()
	body := []byte(fmt.Sprintf(`{"userId": %d}`, userID))
	req, err := http.NewRequest(http.MethodPost, baseURL+"/internal/v1/system/admins/revoke", bytes.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+clientToken)

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
}
