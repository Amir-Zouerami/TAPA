package realtime

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestSocketIO_ConnectEmitAndReceive(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "4", r.URL.Query().Get("EIO"))
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()
		ctx := r.Context()
		_ = c.Write(ctx, websocket.MessageText, []byte(`0{"sid":"abc","pingInterval":25000,"pingTimeout":20000}`))
		_, connectPkt, _ := c.Read(ctx)
		assert.Equal(t, `40{"token":"t"}`, string(connectPkt))
		_ = c.Write(ctx, websocket.MessageText, []byte(`40{"sid":"xyz"}`))
		_, ev, _ := c.Read(ctx)
		assert.Equal(t, `42["hello",{"a":1}]`, string(ev))
		_ = c.Write(ctx, websocket.MessageText, []byte(`42["welcome",{"ok":true}]`))
		_, _, _ = c.Read(ctx)
	}))
	defer srv.Close()

	m := NewManager()
	defer m.CloseAll()
	sess, err := m.ConnectSocketIO(context.Background(), srv.URL, "", `{"token":"t"}`, nil)
	require.NoError(t, err)
	assert.Equal(t, domain.ProtocolSocketIO, sess.Protocol)

	_, err = m.EmitSocketIO(context.Background(), sess.ID, "hello", `{"a":1}`)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		s, _ := m.GetSession(sess.ID)
		for _, ev := range s.Events {
			if ev.Direction == domain.DirIncoming && ev.EventType == "welcome" && ev.Data == `{"ok":true}` {
				return true
			}
		}
		return false
	}, 3*time.Second, 20*time.Millisecond)
}

func TestParseSocketIOEvent_Namespace(t *testing.T) {
	name, data, _, ok := parseSocketIOEvent(`/chat,["msg","hi",2]`, "/chat")
	assert.True(t, ok)
	assert.Equal(t, "msg", name)
	assert.Equal(t, "\"hi\"\n2", data)
	_, _, _, ok = parseSocketIOEvent(`["msg"]`, "/chat")
	assert.False(t, ok)
}

func TestParseSocketIOEvent_AckID(t *testing.T) {
	name, _, ack, ok := parseSocketIOEvent(`12["needs-ack",1]`, "")
	assert.True(t, ok)
	assert.Equal(t, "needs-ack", name)
	assert.Equal(t, "12", ack)
}

func TestSocketIO_BinaryEventLogged(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()
		ctx := r.Context()
		_ = c.Write(ctx, websocket.MessageText, []byte(`0{"sid":"a","pingInterval":25000,"pingTimeout":20000}`))
		_, _, _ = c.Read(ctx)
		_ = c.Write(ctx, websocket.MessageText, []byte(`40{"sid":"x"}`))
		_ = c.Write(ctx, websocket.MessageText, []byte(`451-["file",{"_placeholder":true,"num":0}]`))
		_ = c.Write(ctx, websocket.MessageBinary, []byte{1, 2, 3, 4})
		_, _, _ = c.Read(ctx)
	}))
	defer srv.Close()

	m := NewManager()
	defer m.CloseAll()
	sess, err := m.ConnectSocketIO(context.Background(), srv.URL, "", "", nil)
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		s, _ := m.GetSession(sess.ID)
		for _, ev := range s.Events {
			if ev.EventType == "file" && strings.Contains(ev.Data, "4 B") {
				return true
			}
		}
		return false
	}, 3*time.Second, 20*time.Millisecond)
}

// TestMQTT_LiveBroker runs against any MQTT 5 broker, e.g.
// TAPA_TEST_MQTT_URL=mqtt://localhost:1883 (docker run -p 1883:1883 eclipse-mosquitto:2 with allow_anonymous).
func TestMQTT_LiveBroker(t *testing.T) {
	brokerURL := os.Getenv("TAPA_TEST_MQTT_URL")
	if brokerURL == "" {
		t.Skip("set TAPA_TEST_MQTT_URL to run the MQTT integration test")
	}
	m := NewManager()
	defer m.CloseAll()
	ctx := context.Background()

	sess, err := m.ConnectMQTT(ctx, brokerURL, "", "", "")
	require.NoError(t, err)
	topic := "tapa/test/" + time.Now().Format("150405.000")
	_, err = m.SubscribeMQTT(ctx, sess.ID, topic, 0)
	require.NoError(t, err)
	_, err = m.PublishMQTT(ctx, sess.ID, topic, "hello", 0, false)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		s, _ := m.GetSession(sess.ID)
		for _, ev := range s.Events {
			if ev.Direction == domain.DirIncoming && ev.EventType == topic && ev.Data == "hello" {
				return true
			}
		}
		return false
	}, 5*time.Second, 50*time.Millisecond)

	// Invalid QoS is rejected before touching the broker.
	_, err = m.PublishMQTT(ctx, sess.ID, topic, "x", 3, false)
	assert.Error(t, err)

	_, err = m.Disconnect(sess.ID)
	require.NoError(t, err)
}

func TestMQTT_RejectsBadBrokerURL(t *testing.T) {
	m := NewManager()
	_, err := m.ConnectMQTT(context.Background(), "not a url", "", "", "")
	assert.Error(t, err)
}
