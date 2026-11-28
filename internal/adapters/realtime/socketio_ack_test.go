package realtime

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// sioServer runs script against the server side of an accepted, handshaken Socket.IO connection.
func sioServer(t *testing.T, script func(ctx context.Context, c *websocket.Conn)) *httptest.Server {
	t.Helper()

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()

		ctx := r.Context()
		_ = c.Write(ctx, websocket.MessageText, []byte(`0{"sid":"a","pingInterval":25000,"pingTimeout":20000}`))
		_, _, _ = c.Read(ctx)
		_ = c.Write(ctx, websocket.MessageText, []byte(`40{"sid":"x"}`))

		script(ctx, c)
	}))
}

func TestSocketIO_EventAckIsSentAfterLoggingAndBinaryEventsAreAcked(t *testing.T) {
	acks := make(chan string, 2)
	srv := sioServer(t, func(ctx context.Context, c *websocket.Conn) {
		_ = c.Write(ctx, websocket.MessageText, []byte(`427["need",1]`))
		_ = c.Write(ctx, websocket.MessageText, []byte(`451-9["file",{"_placeholder":true,"num":0}]`))
		_ = c.Write(ctx, websocket.MessageBinary, []byte{1, 2})

		for i := 0; i < 2; i++ {
			_, got, err := c.Read(ctx)
			if err != nil {
				return
			}
			acks <- string(got)
		}
	})
	defer srv.Close()

	m := NewManager()
	defer m.CloseAll()

	_, err := m.ConnectSocketIO(context.Background(), srv.URL, "", "", nil)
	require.NoError(t, err)

	assert.Equal(t, "437[]", <-acks)
	assert.Equal(t, "439[]", <-acks)
}

func TestSocketIO_EmitWithAckLogsServerAck(t *testing.T) {
	srv := sioServer(t, func(ctx context.Context, c *websocket.Conn) {
		_, got, err := c.Read(ctx)
		if err != nil {
			return
		}
		assert.Equal(t, `421["ping",{"a":1}]`, string(got))
		_ = c.Write(ctx, websocket.MessageText, []byte(`431["pong"]`))
		_, _, _ = c.Read(ctx)
	})
	defer srv.Close()

	m := NewManager()
	defer m.CloseAll()

	sess, err := m.ConnectSocketIO(context.Background(), srv.URL, "", "", nil)
	require.NoError(t, err)

	_, err = m.EmitSocketIOWithAck(context.Background(), sess.ID, "ping", `{"a":1}`)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		return hasEvent(m, sess.ID, func(ev domain.StreamEvent) bool {
			return ev.EventType == "ack" && ev.Data == `#1 "pong"`
		})
	}, 3*time.Second, 20*time.Millisecond)
}

func TestSocketIO_BinaryAckLogged(t *testing.T) {
	srv := sioServer(t, func(ctx context.Context, c *websocket.Conn) {
		_ = c.Write(ctx, websocket.MessageText, []byte(`461-4[{"_placeholder":true,"num":0}]`))
		_ = c.Write(ctx, websocket.MessageBinary, []byte{9})
		_, _, _ = c.Read(ctx)
	})
	defer srv.Close()

	m := NewManager()
	defer m.CloseAll()

	sess, err := m.ConnectSocketIO(context.Background(), srv.URL, "", "", nil)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		return hasEvent(m, sess.ID, func(ev domain.StreamEvent) bool {
			return ev.EventType == "ack" && ev.Data != ""
		})
	}, 3*time.Second, 20*time.Millisecond)
}

func TestSocketIO_PingBetweenAttachmentsAndServerDisconnect(t *testing.T) {
	pong := make(chan string, 1)
	srv := sioServer(t, func(ctx context.Context, c *websocket.Conn) {
		_ = c.Write(ctx, websocket.MessageText, []byte(`451-["f",{"_placeholder":true,"num":0}]`))
		_ = c.Write(ctx, websocket.MessageText, []byte(`2`))
		_ = c.Write(ctx, websocket.MessageBinary, []byte{1, 2, 3})

		_, got, err := c.Read(ctx)
		if err == nil {
			pong <- string(got)
		}

		_ = c.Write(ctx, websocket.MessageText, []byte(`41`))
		_, _, _ = c.Read(ctx)
	})
	defer srv.Close()

	m := NewManager()
	defer m.CloseAll()

	sess, err := m.ConnectSocketIO(context.Background(), srv.URL, "", "", nil)
	require.NoError(t, err)

	assert.Equal(t, "3", <-pong)

	require.Eventually(t, func() bool {
		s, _ := m.GetSession(sess.ID)
		return !s.Connected
	}, 3*time.Second, 20*time.Millisecond)

	assert.True(t, hasEvent(m, sess.ID, func(ev domain.StreamEvent) bool {
		return ev.EventType == "f" && ev.Data != ""
	}))
}

func TestSocketIO_DisconnectSendsNamespaceDisconnect(t *testing.T) {
	got := make(chan string, 4)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()

		ctx := r.Context()
		_ = c.Write(ctx, websocket.MessageText, []byte(`0{"sid":"a","pingInterval":25000,"pingTimeout":20000}`))
		_, _, _ = c.Read(ctx)
		_ = c.Write(ctx, websocket.MessageText, []byte(`40/chat,{"sid":"x"}`))

		for {
			_, msg, err := c.Read(ctx)
			if err != nil {
				return
			}
			got <- string(msg)
		}
	}))
	defer srv.Close()

	m := NewManager()
	sess, err := m.ConnectSocketIO(context.Background(), srv.URL, "chat", "", nil)
	require.NoError(t, err)

	_, err = m.Disconnect(sess.ID)
	require.NoError(t, err)

	select {
	case msg := <-got:
		assert.Equal(t, "41/chat,", msg)
	case <-time.After(3 * time.Second):
		t.Fatal("no disconnect packet received")
	}
}

func TestParseSocketIOAck(t *testing.T) {
	id, data, ok := parseSocketIOAck(`/chat,12["a",2]`, "/chat")
	assert.True(t, ok)
	assert.Equal(t, "12", id)
	assert.Equal(t, "\"a\"\n2", data)

	_, _, ok = parseSocketIOAck(`["a"]`, "")
	assert.False(t, ok, "an ack without id is invalid")
}
