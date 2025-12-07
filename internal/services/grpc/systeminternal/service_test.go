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
