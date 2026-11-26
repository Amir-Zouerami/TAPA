package byobsync_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/byobsync"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

const pass = "correct-horse-battery-staple"

func sampleBundle(revision int64) byobsync.SyncBundle {
	return byobsync.SyncBundle{
		Revision:    revision,
		SyncedAt:    time.Now().UTC(),
		Collections: []domain.Collection{{ID: "col-1", Name: "API"}},
	}
}

func TestDecryptBundle_RejectsDowngradeToPlaintext(t *testing.T) {
	require.NoError(t, byobsync.ResetRevisions())

	injected := sampleBundle(1)
	injected.Requests = []domain.Request{{ID: "evil", Name: "inject"}}

	_, err := byobsync.DecryptBundle(injected, pass)
	require.ErrorIs(t, err, byobsync.ErrUnencryptedRemote)

	// "encrypted": true with an empty payload and plaintext arrays is the same attack.
	flagOnly := injected
	flagOnly.Encrypted = true
	_, err = byobsync.DecryptBundle(flagOnly, pass)
	require.ErrorIs(t, err, byobsync.ErrUnencryptedRemote)
}

func TestDecryptBundle_AllowsEmptyBundleAndNoPassphrase(t *testing.T) {
	require.NoError(t, byobsync.ResetRevisions())

	_, err := byobsync.DecryptBundle(byobsync.SyncBundle{}, pass)
	require.NoError(t, err, "a fresh endpoint with nothing stored must be pullable")

	got, err := byobsync.DecryptBundle(sampleBundle(1), "")
	require.NoError(t, err)
	assert.Len(t, got.Collections, 1)
}

func TestDecryptBundle_RejectsRollbackButAcceptsSameAndNewer(t *testing.T) {
	require.NoError(t, byobsync.ResetRevisions())

	older, err := byobsync.EncryptBundle(sampleBundle(10), pass)
	require.NoError(t, err)
	newer, err := byobsync.EncryptBundle(sampleBundle(20), pass)
	require.NoError(t, err)

	_, err = byobsync.DecryptBundle(newer, pass)
	require.NoError(t, err)

	_, err = byobsync.DecryptBundle(older, pass)
	require.ErrorIs(t, err, byobsync.ErrStaleRevision)

	_, err = byobsync.DecryptBundle(newer, pass)
	require.NoError(t, err, "re-pulling the same revision is not a rollback")
}

func TestRevisionFloor_PersistsAcrossRestarts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "byob_revision")
	byobsync.PersistRevisions(path)
	t.Cleanup(func() { byobsync.PersistRevisions("") })

	newer, err := byobsync.EncryptBundle(sampleBundle(50), pass)
	require.NoError(t, err)
	_, err = byobsync.DecryptBundle(newer, pass)
	require.NoError(t, err)

	// Simulate a restart: the in-memory state is dropped, only the file remains.
	byobsync.PersistRevisions(path)

	older, err := byobsync.EncryptBundle(sampleBundle(5), pass)
	require.NoError(t, err)
	_, err = byobsync.DecryptBundle(older, pass)
	require.ErrorIs(t, err, byobsync.ErrStaleRevision)
}

func TestClient_PullAndPush_OverHTTP(t *testing.T) {
	require.NoError(t, byobsync.ResetRevisions())

	var gotAuth string
	var pushed byobsync.SyncBundle

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")

		switch r.URL.Path {
		case "/sync/push":
			_ = json.NewDecoder(r.Body).Decode(&pushed)
		case "/sync/pull":
			_ = json.NewEncoder(w).Encode(sampleBundle(3))
		default:
			http.Error(w, "kaboom detail", http.StatusInternalServerError)
		}
	}))
	defer srv.Close()

	client := byobsync.NewClient()
	ctx := context.Background()

	require.NoError(t, client.Push(ctx, srv.URL+"/", "tok", sampleBundle(7)))
	assert.Equal(t, "Bearer tok", gotAuth)
	assert.EqualValues(t, 7, pushed.Revision)

	got, err := client.Pull(ctx, srv.URL, "tok")
	require.NoError(t, err)
	assert.EqualValues(t, 3, got.Revision)

	_, err = client.Pull(ctx, srv.URL+"/nope", "tok")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "HTTP 500")
	assert.Contains(t, err.Error(), "kaboom detail")
}

func TestClient_RejectsPlainHTTPRemoteHost(t *testing.T) {
	t.Setenv("TAPA_ALLOW_INSECURE_HTTP", "")

	_, err := byobsync.NewClient().Pull(context.Background(), "http://sync.example.com", "tok")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "https")
}
