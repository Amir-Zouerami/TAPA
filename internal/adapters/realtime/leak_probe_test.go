package realtime

import (
	"context"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func settledGoroutines() int {
	for i := 0; i < 10; i++ {
		runtime.GC()
		time.Sleep(30 * time.Millisecond)
	}

	return runtime.NumGoroutine()
}

// TestConnectDisconnectCyclesDoNotLeakGoroutines opens and closes many sessions of each transport
// and checks the goroutine count returns to its baseline.
func TestConnectDisconnectCyclesDoNotLeakGoroutines(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.Header.Get("Accept"), "text/event-stream") {
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			w.(http.Flusher).Flush()
			<-r.Context().Done()

			return
		}

		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}

		defer c.CloseNow()

		for {
			if _, _, err := c.Read(r.Context()); err != nil {
				return
			}
		}
	}))
	defer srv.Close()

	m := NewManager()
	ctx := context.Background()
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")

	// Warm up once so lazily started runtime/http goroutines are part of the baseline.
	warm, err := m.ConnectWebSocket(ctx, wsURL, nil)
	require.NoError(t, err)
	_, _ = m.Disconnect(warm.ID)
	time.Sleep(200 * time.Millisecond)

	baseline := settledGoroutines()

	for i := 0; i < 25; i++ {
		ws, err := m.ConnectWebSocket(ctx, wsURL, nil)
		require.NoError(t, err)
		_, _ = m.Disconnect(ws.ID)

		sse, err := m.ConnectSSE(ctx, srv.URL, nil)
		require.NoError(t, err)
		_, _ = m.Disconnect(sse.ID)
	}

	m.CloseAll()
	time.Sleep(300 * time.Millisecond)

	after := settledGoroutines()
	t.Logf("goroutines: baseline=%d after=%d", baseline, after)
	assert.LessOrEqual(t, after, baseline+3, "sessions must release all goroutines")
}
