package auth_test

import (
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/grpc_gateway/middleware/auth"
	"net/http"
	"testing"
)

func TestExtract(t *testing.T) {
	t.Parallel()

	req := http.Request{
		Header: http.Header{},
	}
	req.Header.Set("Authorization", "Bearer test_token")

	tests := []struct {
		name      string
		token     string
		wantFalse bool
	}{
		{
			name:      "валидный заголовок",
			token:     "Bearer test_token",
			wantFalse: false,
		},
		{
			name:      "невалидный префикс",
			token:     "Beare1r test_token",
			wantFalse: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req.Header.Set("Authorization", tt.token)
			token, flag := auth.Extract(&req)

			if flag == false {
				assert.False(t, flag)
				return
			}

			assert.NotEmpty(t, token)
			assert.True(t, flag)
		})
	}
}
