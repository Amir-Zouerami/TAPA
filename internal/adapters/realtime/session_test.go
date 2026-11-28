package realtime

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

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func wsURL(srv *httptest.Server) string {
	return "ws" + strings.TrimPrefix(srv.URL, "http")
}

func hasEvent(m *Manager, id string, match func(domain.StreamEvent) bool) bool {
	s, err := m.GetSession(id)
	if err != nil {
		return false
	}

	for _, ev := range s.Events {
		if match(ev) {
			return true
		}
	}

	return false
}

func TestSession_EventLogBounded(t *testing.T) {
	sess := newSession(domain.ProtocolWebSocket, "ws", "x", "open", func() {})

	for i := 0; i < maxEventsPerSession+50; i++ {
		sess.record(domain.DirIncoming, "message", "payload")
	}

	snap := sess.snapshot()
	assert.Len(t, snap.Events, maxEventsPerSession)
	assert.Equal(t, maxEventsPerSession+51, snap.EventCount)
}

func TestSession_EventBytesBoundedAndTruncated(t *testing.T) {
	sess := newSession(domain.ProtocolWebSocket, "ws", "x", "open", func() {})
	big := strings.Repeat("a", maxEventDataBytes*2)

	for i := 0; i < 100; i++ {
		sess.record(domain.DirIncoming, "message", big)
	}

	snap := sess.snapshot()
	total := 0
	for _, ev := range snap.Events {
		assert.LessOrEqual(t, len(ev.Data), maxEventDataBytes+64)
		total += len(ev.Data)
	}

	assert.LessOrEqual(t, total, maxSessionLogBytes+maxEventDataBytes)
	assert.Contains(t, snap.Events[len(snap.Events)-1].Data, "truncated")
}

func TestTruncateUTF8_RuneBoundary(t *testing.T) {
	out := truncateUTF8(strings.Repeat("é", 10), 5)
	assert.True(t, strings.HasPrefix(out, "éé"))
	assert.NotContains(t, out, "�")
}

func TestManager_WebSocketBinaryFrames(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()

		_ = c.Write(r.Context(), websocket.MessageBinary, []byte{0xff, 0xfe, 0x01})
		_, _, _ = c.Read(r.Context())
	}))
	defer srv.Close()

	m := NewManager()
	defer m.CloseAll()

	sess, err := m.ConnectWebSocket(context.Background(), wsURL(srv), nil)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		return hasEvent(m, sess.ID, func(ev domain.StreamEvent) bool {
			return ev.EventType == "binary" && strings.Contains(ev.Data, "3 bytes") && strings.Contains(ev.Data, "//4B")
		})
	}, 2*time.Second, 20*time.Millisecond)

	_, err = m.SendWebSocketBinary(context.Background(), sess.ID, "!!notbase64")
	assert.Error(t, err)
}

func TestManager_WebSocketRemoteCloseMarksDisconnected(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		_ = c.Close(websocket.StatusGoingAway, "bye")
	}))
	defer srv.Close()

	m := NewManager()
	defer m.CloseAll()

	sess, err := m.ConnectWebSocket(context.Background(), wsURL(srv), nil)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		s, _ := m.GetSession(sess.ID)
		return !s.Connected && s.Error != ""
	}, 2*time.Second, 20*time.Millisecond)

	assert.True(t, hasEvent(m, sess.ID, func(ev domain.StreamEvent) bool { return ev.EventType == "close" }))

	_, err = m.SendWebSocket(context.Background(), sess.ID, "x")
	assert.Error(t, err)
}

func TestManager_DisconnectPerformsCloseHandshake(t *testing.T) {
	status := make(chan websocket.StatusCode, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()

		_, _, err = c.Read(r.Context())
		status <- websocket.CloseStatus(err)
	}))
	defer srv.Close()

	m := NewManager()
	sess, err := m.ConnectWebSocket(context.Background(), wsURL(srv), nil)
	require.NoError(t, err)

	_, err = m.Disconnect(sess.ID)
	require.NoError(t, err)

	select {
	case got := <-status:
		assert.Equal(t, websocket.StatusNormalClosure, got)
	case <-time.After(3 * time.Second):
		t.Fatal("server never saw the close frame")
	}

	// Disconnect is idempotent and logs "Disconnected" only once.
	again, err := m.Disconnect(sess.ID)
	require.NoError(t, err)

	closes := 0
	for _, ev := range again.Events {
		if ev.EventType == "close" {
			closes++
		}
	}
	assert.Equal(t, 1, closes)
}

func TestManager_PruneKeepsNewestClosedAndLiveSessions(t *testing.T) {
	m := NewManager()

	live := newSession(domain.ProtocolMQTT, "mqtt", "x", "open", func() {})
	live.mu.Lock()
	live.info.Connected = false // MQTT mid-reconnect: disconnected but not terminated
	live.info.StartedAt = time.Now().Add(-time.Hour)
	live.mu.Unlock()
	require.NoError(t, m.register(live))

	for i := 0; i < maxClosedSessions+5; i++ {
		s := newSession(domain.ProtocolWebSocket, "ws", "x", "open", func() {})
		s.shutdown()
		require.NoError(t, m.register(s))
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	assert.Contains(t, m.sessions, live.id)
	assert.Len(t, m.sessions, maxClosedSessions+1)
}

func TestManager_CloseAllRefusesNewSessionsAndReleasesLive(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()
		_, _, _ = c.Read(r.Context())
	}))
	defer srv.Close()

	m := NewManager()
	sess, err := m.ConnectWebSocket(context.Background(), wsURL(srv), nil)
	require.NoError(t, err)

	m.CloseAll()

	got, err := m.GetSession(sess.ID)
	require.NoError(t, err)
	assert.False(t, got.Connected)

	_, err = m.ConnectWebSocket(context.Background(), wsURL(srv), nil)
	assert.ErrorIs(t, err, errManagerClosing)
}

func TestSnapshotSinceReturnsOnlyNewerEvents(t *testing.T) {
	sess := newSession(domain.ProtocolWebSocket, "ws", "x", "open", func() {})

	for i := 0; i < 5; i++ {
		sess.record(domain.DirIncoming, "message", fmt.Sprintf("m%d", i))
	}

	// 6 events so far: open + m0..m4.
	if got := sess.snapshotSince(0); len(got.Events) != 6 {
		t.Fatalf("since 0: want all 6 events, got %d", len(got.Events))
	}

	got := sess.snapshotSince(4)
	if len(got.Events) != 2 || got.Events[0].Data != "m3" || got.Events[1].Data != "m4" {
		t.Fatalf("since 4: want [m3 m4], got %+v", got.Events)
	}

	if got.EventCount != 6 {
		t.Fatalf("event count must be the running total, got %d", got.EventCount)
	}

	if got := sess.snapshotSince(6); len(got.Events) != 0 {
		t.Fatalf("caught up: want no events, got %d", len(got.Events))
	}

	if got := sess.snapshotSince(99); len(got.Events) != 0 {
		t.Fatalf("ahead of session: want no events, got %d", len(got.Events))
	}
}

func TestSnapshotSinceAfterTrimmingReturnsWhatIsRetained(t *testing.T) {
	sess := newSession(domain.ProtocolWebSocket, "ws", "x", "open", func() {})

	total := maxEventsPerSession + 50
	for i := 0; i < total; i++ {
		sess.record(domain.DirIncoming, "message", "x")
	}

	got := sess.snapshotSince(0)
	if len(got.Events) > maxEventsPerSession {
		t.Fatalf("returned %d events, more than the retained cap", len(got.Events))
	}

	if got.EventCount != total+1 {
		t.Fatalf("event count = %d, want %d", got.EventCount, total+1)
	}
}
