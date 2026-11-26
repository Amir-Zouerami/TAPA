package httpguard

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequireSecureURL(t *testing.T) {
	t.Setenv(AllowInsecureEnv, "")

	for _, ok := range []string{"https://sync.example.com", "http://localhost:8080", "http://127.0.0.1:9", "http://[::1]:9"} {
		_, err := RequireSecureURL(ok)
		assert.NoError(t, err, ok)
	}

	for _, bad := range []string{"http://sync.example.com", "ftp://x.example.com", "https://", "not a url"} {
		_, err := RequireSecureURL(bad)
		assert.Error(t, err, bad)
	}

	t.Setenv(AllowInsecureEnv, "1")
	_, err := RequireSecureURL("http://lan-host:8080")
	assert.NoError(t, err)
}

func TestNewClient_RefusesCrossHostRedirect(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) }))
	defer other.Close()

	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL, http.StatusFound)
	}))
	defer origin.Close()

	_, err := NewClient(time.Second).Get(origin.URL)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "different host")
}
