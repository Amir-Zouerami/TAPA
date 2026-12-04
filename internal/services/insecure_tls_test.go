package services

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
)

// TestRealtimeConnect_SelfSignedNeedsExplicitOptIn proves the verification skip is off by default
// and only active when the caller asks for it.
func TestRealtimeConnect_SelfSignedNeedsExplicitOptIn(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.Header.Get("Accept"), "text/event-stream") {
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)

			return
		}

		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}

		defer c.CloseNow()

		_, _, _ = c.Read(r.Context())
	}))
	defer srv.Close()

	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "t.sqlite"))
	require.NoError(t, err)
	defer store.Close()

	svc := NewSuite(store, store, store, memSecrets{}, nil, nil, testAdapters())
	defer Shutdown(ctx, svc)

	wsURL := "wss" + strings.TrimPrefix(srv.URL, "https")

	_, err = svc.ConnectWebSocket(ctx, wsURL, nil, false)
	assert.Error(t, err, "an untrusted certificate must be rejected by default")

	sess, err := svc.ConnectWebSocket(ctx, wsURL, nil, true)
	require.NoError(t, err)
	assert.True(t, sess.Connected)

	_, err = svc.ConnectSSE(ctx, srv.URL, nil, false)
	assert.Error(t, err)

	sse, err := svc.ConnectSSE(ctx, srv.URL, nil, true)
	require.NoError(t, err)
	assert.True(t, sse.Connected)
}
