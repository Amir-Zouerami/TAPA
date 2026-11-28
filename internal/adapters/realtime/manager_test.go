package realtime_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/realtime"
)

func TestManager_WebSocketEcho(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		for {
			typ, msg, err := conn.Read(r.Context())
			if err != nil {
				return
			}
			_ = conn.Write(r.Context(), typ, append([]byte("echo:"), msg...))
		}
	}))
	defer srv.Close()

	mgr := realtime.NewManager()
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	sess, err := mgr.ConnectWebSocket(context.Background(), wsURL, nil)
	require.NoError(t, err)
	assert.True(t, sess.Connected)

	_, err = mgr.SendWebSocket(context.Background(), sess.ID, "ping")
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		cur, err := mgr.GetSession(sess.ID)
		if err != nil {
			return false
		}
		for _, ev := range cur.Events {
			if ev.Data == "echo:ping" {
				return true
			}
		}
		return false
	}, 2*time.Second, 20*time.Millisecond)

	closed, err := mgr.Disconnect(sess.ID)
	require.NoError(t, err)
	assert.False(t, closed.Connected)
}

func TestManager_SSEStream(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		fmt.Fprint(w, "event: tick\ndata: {\"n\":1}\n\n")
		if flusher != nil {
			flusher.Flush()
		}
	}))
	defer srv.Close()

	mgr := realtime.NewManager()
	sess, err := mgr.ConnectSSE(context.Background(), srv.URL, nil)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		cur, err := mgr.GetSession(sess.ID)
		if err != nil {
			return false
		}
		for _, ev := range cur.Events {
			if ev.EventType == "tick" && ev.Data == `{"n":1}` {
				return true
			}
		}
		return false
	}, 2*time.Second, 20*time.Millisecond)
}
