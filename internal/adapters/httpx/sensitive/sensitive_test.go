package sensitive_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx/sensitive"
)

func TestIsName(t *testing.T) {
	for _, n := range []string{"Authorization", "X-Api-Key", "x-csrf-token", "X-Amz-Security-Token", "X-Vault-Token",
		"access_key", "client_secret", "refresh_token", "id_token", "signature", "sig", "key", "apiKey", "Cookie",
		"password", "X-Auth-Token", "accessKey"} {
		assert.True(t, sensitive.IsName(n), n)
	}

	for _, n := range []string{"Content-Type", "Accept", "User-Agent", "page", "limit", "author", "Keep-Alive", ""} {
		assert.False(t, sensitive.IsName(n), n)
	}
}
