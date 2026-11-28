package realtime

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func parseAll(t *testing.T, input string) []sseEvent {
	t.Helper()

	var (
		p      sseParser
		events []sseEvent
	)

	for _, line := range strings.Split(input, "\n") {
		if ev, ok := p.feed(line); ok {
			events = append(events, ev)
		}
	}

	return events
}

func TestSSEParser(t *testing.T) {
	events := parseAll(t, ": comment\nevent: tick\ndata: a\ndata:  b\n\ndata\n\nid: 7\nretry: 100\n\ndata: x")

	require.Len(t, events, 2)
	assert.Equal(t, sseEvent{eventType: "tick", data: "a\n b"}, events[0])
	assert.Equal(t, sseEvent{eventType: "message", data: ""}, events[1])
}

func TestSSEParser_DataCapped(t *testing.T) {
	var p sseParser
	chunk := strings.Repeat("x", 64<<10)

	for i := 0; i < 40; i++ {
		p.feed("data: " + chunk)
	}

	ev, ok := p.dispatch()
	require.True(t, ok)
	assert.LessOrEqual(t, len(ev.data), maxSSEEventBytes+128)
	assert.Contains(t, ev.data, "truncated")
}

func TestSplitSSELines_CRLFAndCR(t *testing.T) {
	scan := func(in string) []string {
		var out []string
		data := []byte(in)

		for {
			adv, tok, _ := splitSSELines(data, true)
			if adv == 0 {
				return out
			}

			out = append(out, string(tok))
			data = data[adv:]
		}
	}

	assert.Equal(t, []string{"a", "b", "c", "d"}, scan("a\r\nb\rc\nd\n"))
	assert.Equal(t, []string{"a"}, scan("a\nincomplete"))
}

func TestManager_SSEPartialEventDroppedAndCloseLogged(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		fmt.Fprint(w, "data: complete\r\n\r\ndata: partial")
	}))
	defer srv.Close()

	m := NewManager()
	defer m.CloseAll()

	sess, err := m.ConnectSSE(context.Background(), srv.URL, nil)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		s, _ := m.GetSession(sess.ID)
		return !s.Connected
	}, 2*time.Second, 20*time.Millisecond)

	assert.True(t, hasEvent(m, sess.ID, func(ev domain.StreamEvent) bool { return ev.Data == "complete" }))
	assert.False(t, hasEvent(m, sess.ID, func(ev domain.StreamEvent) bool { return ev.Data == "partial" }))
	assert.True(t, hasEvent(m, sess.ID, func(ev domain.StreamEvent) bool { return ev.EventType == "close" }))
}

func TestManager_SSERejectsNonEventStream(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, "<html></html>")
	}))
	defer srv.Close()

	_, err := NewManager().ConnectSSE(context.Background(), srv.URL, nil)
	assert.ErrorContains(t, err, "text/event-stream")
}

func TestManager_SSEPostWithBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(w, "data: %s %s\n\n", r.Method, body)
	}))
	defer srv.Close()

	m := NewManager()
	defer m.CloseAll()

	sess, err := m.ConnectSSEWithOptions(context.Background(), srv.URL, nil, ConnectOptions{Method: "POST", Body: "hi"})
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		return hasEvent(m, sess.ID, func(ev domain.StreamEvent) bool { return ev.Data == "POST hi" })
	}, 2*time.Second, 20*time.Millisecond)
}

func TestSSEParser_TracksLastIDAndRetry(t *testing.T) {
	var p sseParser

	for _, line := range []string{"id: 41", "retry: 250", "data: x", ""} {
		p.feed(line)
	}

	assert.Equal(t, "41", p.lastID)
	assert.Equal(t, 250*time.Millisecond, p.retryDelay())

	// An id with NUL is ignored; a later event without an id keeps the previous one.
	for _, line := range []string{"id: bad\x00id", "data: y", "", "data: z", ""} {
		p.feed(line)
	}

	assert.Equal(t, "41", p.lastID)

	p.retry = 24 * time.Hour
	assert.Equal(t, maxSSERetry, p.retryDelay())

	var fresh sseParser
	assert.Equal(t, sseDefaultRetry, fresh.retryDelay())
}

func TestManager_SSEReconnectsWithLastEventID(t *testing.T) {
	var (
		attempts atomic.Int32
		resumeID atomic.Value
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")

		if attempts.Add(1) == 1 {
			fmt.Fprint(w, "id: 7\nretry: 20\ndata: first\n\n")
			return
		}

		resumeID.Store(r.Header.Get("Last-Event-ID"))
		fmt.Fprint(w, "id: 8\ndata: second\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()

	m := NewManager()
	defer m.CloseAll()

	sess, err := m.ConnectSSE(context.Background(), srv.URL, nil)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		return hasEvent(m, sess.ID, func(ev domain.StreamEvent) bool { return ev.Data == "second" })
	}, 3*time.Second, 20*time.Millisecond)

	assert.Equal(t, "7", resumeID.Load())
	assert.True(t, hasEvent(m, sess.ID, func(ev domain.StreamEvent) bool { return ev.EventType == "reconnect" }))

	live, err := m.GetSession(sess.ID)
	require.NoError(t, err)
	assert.True(t, live.Connected, "the session stays open across a reconnect")
}

func TestManager_SSEGivesUpAfterRepeatedFailures(t *testing.T) {
	prev := sseDefaultRetry
	sseDefaultRetry = 5 * time.Millisecond

	defer func() { sseDefaultRetry = prev }()

	var attempts atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if attempts.Add(1) == 1 {
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "id: 1\ndata: only\n\n")

			return
		}

		http.Error(w, "gone", http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	m := NewManager()
	defer m.CloseAll()

	sess, err := m.ConnectSSE(context.Background(), srv.URL, nil)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		s, _ := m.GetSession(sess.ID)
		return !s.Connected
	}, 3*time.Second, 20*time.Millisecond)

	assert.Equal(t, int32(1+maxSSEReconnects), attempts.Load())
	assert.True(t, hasEvent(m, sess.ID, func(ev domain.StreamEvent) bool {
		return ev.EventType == "close" && strings.Contains(ev.Data, "gave up")
	}))
}

func TestManager_SSEDoesNotReconnectAfterPlainClose(t *testing.T) {
	var attempts atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: done\n\n")
	}))
	defer srv.Close()

	m := NewManager()
	defer m.CloseAll()

	sess, err := m.ConnectSSE(context.Background(), srv.URL, nil)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		s, _ := m.GetSession(sess.ID)
		return !s.Connected
	}, 2*time.Second, 20*time.Millisecond)

	assert.Equal(t, int32(1), attempts.Load())
}

func TestManager_SSEPostNeverReconnects(t *testing.T) {
	var attempts atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "id: 1\nretry: 10\ndata: x\n\n")
	}))
	defer srv.Close()

	m := NewManager()
	defer m.CloseAll()

	sess, err := m.ConnectSSEWithOptions(context.Background(), srv.URL, nil, ConnectOptions{Method: "POST", Body: "{}"})
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		s, _ := m.GetSession(sess.ID)
		return !s.Connected
	}, 2*time.Second, 20*time.Millisecond)

	time.Sleep(100 * time.Millisecond)
	assert.Equal(t, int32(1), attempts.Load())
}

func TestManager_SSEDisconnectDuringReconnectWaitStops(t *testing.T) {
	var attempts atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "id: 1\nretry: 60000\ndata: x\n\n")
	}))
	defer srv.Close()

	m := NewManager()
	defer m.CloseAll()

	sess, err := m.ConnectSSE(context.Background(), srv.URL, nil)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		return hasEvent(m, sess.ID, func(ev domain.StreamEvent) bool { return ev.EventType == "reconnect" })
	}, 2*time.Second, 10*time.Millisecond)

	_, err = m.Disconnect(sess.ID)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		s, _ := m.GetSession(sess.ID)
		return !s.Connected
	}, 2*time.Second, 10*time.Millisecond)

	assert.Equal(t, int32(1), attempts.Load())
}
