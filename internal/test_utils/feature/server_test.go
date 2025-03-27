package feature

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestNewTestServer(t *testing.T) {
	testServer := NewTestServer(t)
	defer testServer.Close(t)

	assert.IsType(t, &TestServer{}, testServer)
}
