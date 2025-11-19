package ping_test

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/feature"
	"gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/v2/gen/ping"
)

func TestPing(t *testing.T) {
	server := feature.NewTestServer(t).Server
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/v1/ping")
	assert.NoError(t, err)
	defer resp.Body.Close()

	read, err := io.ReadAll(resp.Body)
	assert.NoError(t, err)

	pingResponse := &ping.PingResponse{}
	err = json.Unmarshal(read, pingResponse)
	assert.NoError(t, err)

	assert.Equal(t, "pong", pingResponse.Message)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}
