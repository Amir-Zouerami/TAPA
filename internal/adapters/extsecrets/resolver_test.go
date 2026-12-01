package extsecrets

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testResolver(env map[string]string) *Resolver {
	r := NewResolver()
	r.getenv = func(k string) string { return env[k] }
	r.readFile = func(string) ([]byte, error) { return nil, os.ErrNotExist }
	return r
}

func TestIsReference(t *testing.T) {
	assert.True(t, IsReference("vault://secret/a#b"))
	assert.True(t, IsReference(" op://V/I/f"))
	assert.True(t, IsReference("awssm://x"))
	assert.False(t, IsReference("https://example.com"))
}

func TestResolve_VaultKV2AndCache(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		assert.Equal(t, "tok", r.Header.Get("X-Vault-Token"))
		assert.Equal(t, "/v1/secret/data/app/db", r.URL.Path)
		_, _ = w.Write([]byte(`{"data":{"data":{"password":"hunter2"},"metadata":{"version":1}}}`))
	}))
	defer srv.Close()
	r := testResolver(map[string]string{"VAULT_ADDR": srv.URL, "VAULT_TOKEN": "tok"})

	for i := 0; i < 2; i++ {
		v, err := r.Resolve(context.Background(), "vault://secret/app/db#password")
		require.NoError(t, err)
		assert.Equal(t, "hunter2", v)
	}
	assert.EqualValues(t, 1, hits.Load(), "second lookup must come from cache")
}

func TestResolve_VaultKV1Fallback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/kv/app" {
			_, _ = w.Write([]byte(`{"data":{"value":"v1-secret"}}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()
	r := testResolver(map[string]string{"VAULT_ADDR": srv.URL, "VAULT_TOKEN": "tok"})
	v, err := r.Resolve(context.Background(), "vault://kv/app")
	require.NoError(t, err)
	assert.Equal(t, "v1-secret", v)
}

func TestResolve_VaultErrors(t *testing.T) {
	_, err := testResolver(nil).Resolve(context.Background(), "vault://secret/a#b")
	assert.ErrorContains(t, err, "VAULT_ADDR")
	_, err = testResolver(map[string]string{"VAULT_ADDR": "https://x"}).Resolve(context.Background(), "vault://secret/a#b")
	assert.ErrorContains(t, err, "no token")
}

func TestResolve_AWSJSONKeyAndOnePassword(t *testing.T) {
	r := testResolver(nil)
	r.awsFetch = func(_ context.Context, id string) (string, error) {
		assert.Equal(t, "prod/db", id)
		return `{"password":"p4ss"}`, nil
	}
	r.runOP = func(_ context.Context, ref string) (string, error) { return "op-" + ref, nil }

	v, err := r.Resolve(context.Background(), "awssm://prod/db#password")
	require.NoError(t, err)
	assert.Equal(t, "p4ss", v)

	v, err = r.Resolve(context.Background(), "op://Vault/Item/field")
	require.NoError(t, err)
	assert.Equal(t, "op-op://Vault/Item/field", v)

	plain, err := r.Resolve(context.Background(), "plain")
	require.NoError(t, err)
	assert.Equal(t, "plain", plain)
}

func TestResolve_VaultDoesNotFollowRedirectsOrUseCleartextRemotely(t *testing.T) {
	var leaked atomic.Bool
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		leaked.Store(r.Header.Get("X-Vault-Token") != "")
	}))
	defer other.Close()

	vault := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL, http.StatusTemporaryRedirect)
	}))
	defer vault.Close()

	r := testResolver(map[string]string{"VAULT_ADDR": vault.URL, "VAULT_TOKEN": "tok"})
	_, err := r.Resolve(context.Background(), "vault://secret/app#k")
	assert.Error(t, err)
	assert.False(t, leaked.Load(), "the token must never be forwarded to a redirect target")

	remote := testResolver(map[string]string{"VAULT_ADDR": "http://vault.example.com:8200", "VAULT_TOKEN": "tok"})
	_, err = remote.Resolve(context.Background(), "vault://secret/app#k")
	assert.ErrorContains(t, err, "cleartext")
}

func TestResolve_NonReferenceIsReturnedUnchanged(t *testing.T) {
	got, err := testResolver(nil).Resolve(context.Background(), "  padded value ")
	require.NoError(t, err)
	assert.Equal(t, "  padded value ", got)
}

func TestResolve_SharedLookupSurvivesFirstCallerCancel(t *testing.T) {
	r := testResolver(nil)
	started := make(chan struct{})
	release := make(chan struct{})
	r.runOP = func(ctx context.Context, ref string) (string, error) {
		close(started)
		select {
		case <-release:
			return "secret", nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}

	cancelCtx, cancel := context.WithCancel(context.Background())
	first := make(chan error, 1)
	go func() {
		_, err := r.Resolve(cancelCtx, "op://V/I/f")
		first <- err
	}()

	<-started
	cancel()
	close(release)

	got, err := r.Resolve(context.Background(), "op://V/I/f")
	require.NoError(t, err)
	assert.Equal(t, "secret", got)
	<-first
}
