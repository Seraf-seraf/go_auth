package auth_test

import (
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/grpc_gateway/middleware/auth"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token/types"
	"net/http"
	"testing"
)

func TestExtract(t *testing.T) {
	t.Parallel()

	req := http.Request{
		Header: http.Header{},
	}

	tests := []struct {
		name          string
		headerName    string
		headerValue   string
		expectedToken string
		tokenType     types.Type
		wantErr       bool
	}{
		{
			name:          "валидный заголовок",
			headerName:    "Authorization",
			headerValue:   "Bearer test_token",
			expectedToken: "test_token",
			tokenType:     types.AccessToken,
			wantErr:       false,
		},
		{
			name:          "невалидный заголовок",
			headerName:    "Authorization",
			headerValue:   "Bear111er test_token",
			expectedToken: "",
			tokenType:     "",
			wantErr:       true,
		},
		{
			name:          "refresh токен",
			headerName:    "X-Refresh-Token",
			headerValue:   "token",
			expectedToken: "token",
			tokenType:     types.RefreshToken,
			wantErr:       false,
		},
		{
			name:          "reset password токен",
			headerName:    "X-Reset-Password-Token",
			headerValue:   "token",
			expectedToken: "token",
			tokenType:     types.ResetPasswordToken,
			wantErr:       false,
		},
		{
			name:          "нет токена",
			headerName:    "",
			headerValue:   "token",
			expectedToken: "",
			tokenType:     "",
			wantErr:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req.Header = http.Header{}
			req.Header.Set(tt.headerName, tt.headerValue)
			tokenFromHeader, typ, err := auth.Extract(&req)

			assert.Equal(t, tt.expectedToken, tokenFromHeader)
			assert.Equal(t, tt.tokenType, typ)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
