package utils

import (
	"crypto/rsa"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestParsePemKeys(t *testing.T) {
	privateKey, publicKey, err := ParsePemKeys(
		GetPathFromProjectRoot("internal/test/testdata/key.test"),
		GetPathFromProjectRoot("internal/test/testdata/crt.test"),
	)

	assert.NoError(t, err)
	assert.IsType(t, &rsa.PrivateKey{}, privateKey)
	assert.IsType(t, &rsa.PublicKey{}, publicKey)
}
