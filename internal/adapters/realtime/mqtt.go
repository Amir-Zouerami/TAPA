package realtime

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/eclipse/paho.golang/autopaho"
	"github.com/eclipse/paho.golang/packets"
	"github.com/eclipse/paho.golang/paho"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

const (
	mqttOpTimeout         = 5 * time.Second
	mqttDisconnectTimeout = 2 * time.Second
	mqttReconnectDelay    = 2 * time.Second
)

// ConnectMQTT connects to an MQTT 5.0 broker (e.g. mqtt://127.0.0.1:1883 or ws://...)
// via autopaho and records incoming PUBLISH messages in the bounded session event log.
func (m *Manager) ConnectMQTT(
	ctx context.Context,
	brokerURL string,
	clientID string,
	username string,
	password string,
) (domain.StreamSession, error) {
	return m.ConnectMQTTWithOptions(ctx, brokerURL, clientID, username, password, ConnectOptions{})
}

// ConnectMQTTWithOptions is ConnectMQTT with TLS options (InsecureTLS for self-signed brokers).
func (m *Manager) ConnectMQTTWithOptions(
	ctx context.Context,
	brokerURL string,
	clientID string,
	username string,
	password string,
	opts ConnectOptions,
) (domain.StreamSession, error) {
	parsed, err := url.Parse(strings.TrimSpace(brokerURL))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return domain.StreamSession{}, fmt.Errorf("invalid MQTT broker URL %q (expected e.g. mqtt://127.0.0.1:1883)", brokerURL)
	}

	if strings.TrimSpace(clientID) == "" {
		clientID = "tapa-" + uuid.NewString()[:8]
	}

	sessionCtx, cancel := context.WithCancel(context.Background())
	sess := newSession(domain.ProtocolMQTT, "mqtt", brokerURL, "Connecting to MQTT broker "+brokerURL, cancel)

	cliCfg, err := newMQTTConfig(sess, parsed, clientID, opts)
	if err != nil {
		cancel()
		return domain.StreamSession{}, fmt.Errorf("mqtt proxy: %w", err)
	}
	if username != "" {
		cliCfg.ConnectUsername = username
		cliCfg.ConnectPassword = []byte(password)
	}

	cm, err := autopaho.NewConnection(sessionCtx, cliCfg)
	if err != nil {
		cancel()
		return domain.StreamSession{}, fmt.Errorf("mqtt init: %w", err)
	}

	dialCtx, dialCancel := context.WithTimeout(ctx, 10*time.Second)
	defer dialCancel()

	if err := cm.AwaitConnection(dialCtx); err != nil {
		cancel()
		disconnectMQTT(cm)
		return domain.StreamSession{}, fmt.Errorf("mqtt connect: %w", err)
	}

	sess.mu.Lock()
	sess.mqttConn = cm
	sess.mu.Unlock()

	if err := m.registerOrShutdown(sess); err != nil {
		return domain.StreamSession{}, err
	}

	return sess.snapshot(), nil
}

// disconnectMQTT stops autopaho's reconnect loop, waiting a bounded time for a clean DISCONNECT.
func disconnectMQTT(cm *autopaho.ConnectionManager) {
	ctx, cancel := context.WithTimeout(context.Background(), mqttDisconnectTimeout)
	defer cancel()

	_ = cm.Disconnect(ctx)
}

// newMQTTConfig wires autopaho's callbacks to the session: connection state, reconnect with
// resubscription, and incoming messages.
func newMQTTConfig(sess *liveSession, broker *url.URL, clientID string, opts ConnectOptions) (autopaho.ClientConfig, error) {
	cfg := autopaho.ClientConfig{
		ServerUrls:                    []*url.URL{broker},
		KeepAlive:                     30,
		CleanStartOnInitialConnection: true,
		ReconnectBackoff:              autopaho.NewConstantBackoff(mqttReconnectDelay),

		OnConnectionUp: func(cm *autopaho.ConnectionManager, _ *paho.Connack) {
			sess.onMQTTConnectionUp(cm)
		},
		OnConnectionDown: func() bool {
			sess.onMQTTDown("Connection to the broker was lost")
			return true // keep reconnecting
		},
		OnConnectError: func(err error) {
			sess.setError(err.Error())
		},

		ClientConfig: paho.ClientConfig{
			ClientID: clientID,
			OnServerDisconnect: func(d *paho.Disconnect) {
				sess.onMQTTDown(fmt.Sprintf("Broker disconnected (reason code %d)", d.ReasonCode))
			},
			OnClientError: func(err error) {
				sess.setError(err.Error())
				sess.onMQTTDown("Connection error: " + err.Error())
			},
			OnPublishReceived: []func(paho.PublishReceived) (bool, error){
				func(pr paho.PublishReceived) (bool, error) {
					sess.record(domain.DirIncoming, pr.Packet.Topic, mqttPayloadText(pr.Packet.Payload))
					return true, nil
				},
			},
		},
	}

	if opts.InsecureTLS {
		cfg.TlsCfg = &tls.Config{InsecureSkipVerify: true} //nolint:gosec // explicit user toggle
	}

	if err := applyMQTTProxy(&cfg, opts); err != nil {
		return autopaho.ClientConfig{}, err
	}

	return cfg, nil
}

func mqttBrokerAddr(broker *url.URL) (addr string, useTLS bool) {
	scheme := strings.ToLower(broker.Scheme)
	useTLS = scheme == "tls" || scheme == "ssl" || scheme == "mqtts"

	port := broker.Port()
	if port == "" {
		if useTLS {
			port = "8883"
		} else {
			port = "1883"
		}
	}

	return net.JoinHostPort(broker.Hostname(), port), useTLS
}

func dialMQTTBroker(ctx context.Context, c autopaho.ClientConfig, broker *url.URL, pURL *url.URL) (net.Conn, error) {
	addr, useTLS := mqttBrokerAddr(broker)
	rawConn, err := httpx.DialThroughProxy(ctx, pURL, "tcp", addr)
	if err != nil {
		return nil, err
	}

	if !useTLS {
		return rawConn, nil
	}

	tlsCfg := c.TlsCfg
	if tlsCfg == nil {
		tlsCfg = &tls.Config{ServerName: broker.Hostname()}
	} else if tlsCfg.ServerName == "" {
		tlsCfg = tlsCfg.Clone()
		tlsCfg.ServerName = broker.Hostname()
	}

	tlsConn := tls.Client(rawConn, tlsCfg)
	if err := tlsConn.HandshakeContext(ctx); err != nil {
		_ = rawConn.Close()
		return nil, err
	}

	return packets.NewThreadSafeConn(tlsConn), nil
}

// applyMQTTProxy wires the configured proxy policy (none, custom + bypass, or system) into both
// WebSocket MQTT brokers and raw TCP/TLS MQTT brokers.
func applyMQTTProxy(cfg *autopaho.ClientConfig, opts ConnectOptions) error {
	proxyFn, err := httpx.ProxyFuncForOptions(opts.ProxyOff, opts.ProxyURL, opts.ProxyBypass)
	if err != nil {
		return err
	}

	if proxyFn != nil {
		cfg.WebSocketCfg = &autopaho.WebSocketConfig{
			Dialer: func(_ *url.URL, tlsCfg *tls.Config) *websocket.Dialer {
				d := *websocket.DefaultDialer
				d.TLSClientConfig = tlsCfg
				d.Proxy = func(r *http.Request) (*url.URL, error) {
					return proxyFn(r.URL)
				}
				return &d
			},
		}
	} else if opts.ProxyOff {
		cfg.WebSocketCfg = &autopaho.WebSocketConfig{
			Dialer: func(_ *url.URL, tlsCfg *tls.Config) *websocket.Dialer {
				d := *websocket.DefaultDialer
				d.TLSClientConfig = tlsCfg
				d.Proxy = nil
				return &d
			},
		}
	}

	cfg.AttemptConnection = func(ctx context.Context, c autopaho.ClientConfig, broker *url.URL) (net.Conn, error) {
		var pURL *url.URL
		if proxyFn != nil {
			var resolveErr error
			pURL, resolveErr = proxyFn(broker)
			if resolveErr != nil {
				return nil, fmt.Errorf("resolve proxy for %s: %w", broker.Host, resolveErr)
			}
		}

		return dialMQTTBroker(ctx, c, broker, pURL)
	}

	return nil
}

// mqttPayloadText shows text payloads verbatim and anything else as sized base64.
func mqttPayloadText(payload []byte) string {
	if utf8.Valid(payload) {
		return string(payload)
	}

	return describeBinary(payload)
}

// onMQTTConnectionUp marks the session connected. On a reconnect the broker has dropped the
// session state (clean start), so every tracked filter is subscribed again.
func (s *liveSession) onMQTTConnectionUp(sub mqttSubscriber) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}

	reconnect := s.mqttUp
	s.mqttUp = true
	s.info.Connected = true
	s.info.Error = ""
	subs := s.subs.list()
	s.mu.Unlock()

	if !reconnect {
		return
	}

	s.record(domain.DirSystem, "reconnect", "Reconnected to the broker")
	if len(subs) == 0 {
		return
	}

	// OnConnectionUp must not block, and Subscribe waits for the broker's answer.
	go s.resubscribe(sub, subs)
}

func (s *liveSession) resubscribe(sub mqttSubscriber, subs []paho.SubscribeOptions) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := resubscribeAll(ctx, sub, subs); err != nil {
		s.record(domain.DirSystem, "error", "Resubscribe failed: "+err.Error())
		return
	}

	s.record(domain.DirSystem, "subscribe", fmt.Sprintf("Resubscribed to %d topic filter(s)", len(subs)))
}

// onMQTTDown flips the session to disconnected (autopaho keeps retrying) and logs why, once per outage.
func (s *liveSession) onMQTTDown(reason string) {
	s.mu.Lock()
	if s.closed || !s.info.Connected {
		s.mu.Unlock()
		return
	}

	s.info.Connected = false
	s.mu.Unlock()

	s.record(domain.DirSystem, "close", reason)
}

// SubscribeMQTT subscribes an active MQTT session to a topic filter with QoS 0/1/2. The filter is
// remembered and subscribed again after an automatic reconnect.
func (m *Manager) SubscribeMQTT(
	ctx context.Context,
	sessionID string,
	topic string,
	qos int,
) (domain.StreamSession, error) {
	sess, cm, err := m.mqttSession(sessionID, topic, qos)
	if err != nil {
		return domain.StreamSession{}, err
	}

	subCtx, cancel := context.WithTimeout(ctx, mqttOpTimeout)
	defer cancel()

	opt := paho.SubscribeOptions{Topic: topic, QoS: byte(qos)}
	suback, err := cm.Subscribe(subCtx, &paho.Subscribe{Subscriptions: []paho.SubscribeOptions{opt}})
	if err != nil {
		return domain.StreamSession{}, fmt.Errorf("mqtt subscribe: %w", err)
	}

	if err := checkSuback(suback, 1); err != nil {
		return domain.StreamSession{}, err
	}

	sess.mu.Lock()
	sess.subs.add(opt)
	sess.mu.Unlock()

	granted := suback.Reasons[0]
	sess.record(domain.DirSystem, "subscribe", fmt.Sprintf("Subscribed to %s (requested QoS %d, granted QoS %d)", topic, qos, granted))

	return sess.snapshot(), nil
}

// UnsubscribeMQTT removes a topic filter from an active MQTT session.
func (m *Manager) UnsubscribeMQTT(ctx context.Context, sessionID string, topic string) (domain.StreamSession, error) {
	sess, cm, err := m.mqttSession(sessionID, topic, 0)
	if err != nil {
		return domain.StreamSession{}, err
	}

	unsubCtx, cancel := context.WithTimeout(ctx, mqttOpTimeout)
	defer cancel()

	if _, err := cm.Unsubscribe(unsubCtx, &paho.Unsubscribe{Topics: []string{topic}}); err != nil {
		return domain.StreamSession{}, fmt.Errorf("mqtt unsubscribe: %w", err)
	}

	sess.mu.Lock()
	sess.subs.remove(topic)
	sess.mu.Unlock()

	sess.record(domain.DirSystem, "unsubscribe", "Unsubscribed from "+topic)

	return sess.snapshot(), nil
}

// PublishMQTT publishes a payload to an MQTT topic on an active session.
func (m *Manager) PublishMQTT(
	ctx context.Context,
	sessionID string,
	topic string,
	payload string,
	qos int,
	retain bool,
) (domain.StreamSession, error) {
	sess, cm, err := m.mqttSession(sessionID, topic, qos)
	if err != nil {
		return domain.StreamSession{}, err
	}

	pubCtx, cancel := context.WithTimeout(ctx, mqttOpTimeout)
	defer cancel()

	resp, err := cm.Publish(pubCtx, &paho.Publish{
		Topic:   topic,
		QoS:     byte(qos),
		Retain:  retain,
		Payload: []byte(payload),
	})
	if err != nil {
		return domain.StreamSession{}, fmt.Errorf("mqtt publish: %w", err)
	}

	if err := checkPublishResponse(resp); err != nil {
		return domain.StreamSession{}, err
	}

	sess.record(domain.DirOutgoing, topic, payload)

	return sess.snapshot(), nil
}

// mqttSession resolves a live MQTT session and validates the topic and QoS shared by every operation.
func (m *Manager) mqttSession(sessionID, topic string, qos int) (*liveSession, *autopaho.ConnectionManager, error) {
	sess, err := m.getLive(sessionID)
	if err != nil {
		return nil, nil, err
	}

	cm, err := sess.acquireMQTT()
	if err != nil {
		return nil, nil, err
	}

	if strings.TrimSpace(topic) == "" {
		return nil, nil, fmt.Errorf("topic is required")
	}

	if qos < 0 || qos > 2 {
		return nil, nil, fmt.Errorf("invalid QoS %d: must be 0, 1, or 2", qos)
	}

	return sess, cm, nil
}
