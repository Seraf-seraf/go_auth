package auth_test

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/test/feature"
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
		})
	}
}
