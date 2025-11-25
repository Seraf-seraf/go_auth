package systeminternal_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/lib/pq"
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
		Scopes:           pq.StringArray{"tokens.issue"},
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
