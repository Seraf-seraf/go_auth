package user_test

import (
	"encoding/json"
	"fmt"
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

// UpdateUserResponse Тестовая структура
type UpdateUserResponse struct {
	Data *UserDTO `json:"data,omitempty"`
}

// UserDTO Тестовая структура, где поле ID имеет тип строка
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
		strings.NewReader(`{"email": "test@test.com", "password": "password"}`),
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

	userID := "1"
	assert.NoError(t, err, "Ошибка получения subject из токена")

	tests := []struct {
		name        string
		userID      string
		email       string
		newPassword string
		token       string
		httpStatus  int
	}{
		{
			name:        "валидный payload",
			userID:      userID,
			email:       "test123@test.com",
			newPassword: "password123",
			token:       "Bearer " + tokenResp.AccessToken,
			httpStatus:  http.StatusOK,
		},
		{
			name:        "короткий пароль",
			userID:      userID,
			email:       "test@test.com",
			newPassword: "",
			token:       "Bearer " + tokenResp.AccessToken,
			httpStatus:  http.StatusBadRequest,
		},
		{
			name:        "неверный формат почты",
			userID:      userID,
			email:       "testtest.com",
			newPassword: "",
			token:       "Bearer " + tokenResp.AccessToken,
			httpStatus:  http.StatusBadRequest,
		},
		{
			name:        "другой id пользователя",
			userID:      "2",
			email:       "test@test.com",
			newPassword: "password",
			token:       "Bearer " + tokenResp.AccessToken,
			httpStatus:  http.StatusForbidden,
		},
		{
			name:        "пользователь не аутентифицирован",
			userID:      userID,
			token:       "",
			email:       "test@test.com",
			newPassword: "password",
			httpStatus:  http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err = http.NewRequest(
				http.MethodPatch,
				s.testServer.URL+"/api/v1/users/"+tt.userID,
				strings.NewReader(
					fmt.Sprintf(`{"email": "%s", "newPassword": "%s"}`, tt.email, tt.newPassword),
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
