package services

import (
	"context"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// TestConcurrentSavesNeverDropAKeychainSecret is a smoke test for the save lock: it hammers one
// request with overlapping saves that alternate between keeping a stored secret and replacing it;
// whichever save lands last, the stored request must still point at a keychain entry that exists.
// The harmful interleaving is too narrow to hit reliably, so this guards against gross regressions
// (deadlocks, lost entries) rather than proving the absence of the race.
func TestConcurrentSavesNeverDropAKeychainSecret(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "t.sqlite"))
	require.NoError(t, err)
	defer store.Close()

	secrets := &lockedSecrets{inner: memSecrets{}}
	svc := NewSuite(store, store, store, secrets, nil, nil, testAdapters())

	_, err = svc.SaveCollection(ctx, domain.Collection{ID: "c1", Name: "C"})
	require.NoError(t, err)

	base := domain.Request{
		ID: "r1", CollectionID: "c1", Name: "R", Method: domain.MethodGET, URL: "http://x",
		Auth: domain.AuthConfig{Type: domain.AuthBearer, BearerToken: "first"},
	}
	_, err = svc.SaveRequest(ctx, base)
	require.NoError(t, err)

	var wg sync.WaitGroup
	for i := 0; i < 40; i++ {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()

			req := base
			if i%2 == 0 {
				req.Auth.BearerToken = domain.KeychainPlaceholder // keep what is stored
			} else {
				req.Auth.BearerToken = "rotated"
			}

			_, _ = svc.SaveRequest(ctx, req)
		}(i)
	}

	wg.Wait()

	reqs, err := store.ListRequests(ctx)
	require.NoError(t, err)

	var stored domain.Request
	for _, r := range reqs {
		if r.ID == "r1" {
			stored = r
		}
	}

	require.Equal(t, "r1", stored.ID)
	require.Equal(t, domain.KeychainPlaceholder, stored.Auth.BearerToken)

	_, err = secrets.GetSecret(ctx, authSecretKey(secretEntityRequest, "r1", "bearerToken"))
	assert.NoError(t, err, "the stored request must still have its secret")
}

// lockedSecrets makes the in-memory test store safe for concurrent use.
type lockedSecrets struct {
	mu    sync.Mutex
	inner memSecrets
}

func (l *lockedSecrets) GetSecret(ctx context.Context, k string) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	return l.inner.GetSecret(ctx, k)
}

func (l *lockedSecrets) SetSecret(ctx context.Context, k, v string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	return l.inner.SetSecret(ctx, k, v)
}

func (l *lockedSecrets) DeleteSecret(ctx context.Context, k string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	return l.inner.DeleteSecret(ctx, k)
}
