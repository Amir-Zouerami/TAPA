package byobsync_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/byobsync"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestEncryptAndDecryptBundle(t *testing.T) {
	orig := byobsync.SyncBundle{
		Revision: 42,
		SyncedAt: time.Now().UTC(),
		Collections: []domain.Collection{
			{ID: "col-1", Name: "Secret API"},
		},
		Requests: []domain.Request{
			{ID: "req-1", CollectionID: "col-1", Name: "Ping", Method: domain.MethodGET, URL: "https://api.test/ping"},
		},
	}

	sealed, err := byobsync.EncryptBundle(orig, "correct-horse-battery-staple")
	require.NoError(t, err)
	assert.True(t, sealed.Encrypted)
	assert.NotEmpty(t, sealed.EncryptedPayload)
	assert.Empty(t, sealed.Collections)
	assert.Empty(t, sealed.Requests)

	_, wrongErr := byobsync.DecryptBundle(sealed, "wrong-passphrase")
	require.Error(t, wrongErr)

	unsealed, err := byobsync.DecryptBundle(sealed, "correct-horse-battery-staple")
	require.NoError(t, err)
	assert.False(t, unsealed.Encrypted)
	require.Len(t, unsealed.Collections, 1)
	assert.Equal(t, "Secret API", unsealed.Collections[0].Name)
	require.Len(t, unsealed.Requests, 1)
	assert.Equal(t, "Ping", unsealed.Requests[0].Name)

	// Tampering with Revision (bound via GCM AAD) must fail decryption.
	tamperedMeta := sealed
	tamperedMeta.Revision = 99
	_, metaErr := byobsync.DecryptBundle(tamperedMeta, "correct-horse-battery-staple")
	require.Error(t, metaErr)

	// Empty/whitespace passphrase must not encrypt, and decrypting an encrypted bundle with empty passphrase must fail.
	plainBundle, err := byobsync.EncryptBundle(orig, "   ")
	require.NoError(t, err)
	assert.False(t, plainBundle.Encrypted)
	_, emptyErr := byobsync.DecryptBundle(sealed, "   ")
	require.Error(t, emptyErr)

	// Truncated payload must fail cleanly.
	truncated := sealed
	truncated.EncryptedPayload = "YWJj"
	_, truncErr := byobsync.DecryptBundle(truncated, "correct-horse-battery-staple")
	require.Error(t, truncErr)
}
