package realtime

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// ConnectOptions tunes how a realtime connection is established.
type ConnectOptions = domain.StreamConnectOptions

// Manager owns every live realtime session (WebSocket, SSE, Socket.IO, MQTT) and their bounded logs.
type Manager struct {
	mu       sync.RWMutex
	sessions map[string]*liveSession
	closing  bool
}

// NewManager creates a realtime connection manager.
func NewManager() *Manager {
	return &Manager{
		sessions: make(map[string]*liveSession),
	}
}

var errManagerClosing = errors.New("realtime manager is shutting down")

// register makes a new session reachable by id. After CloseAll it refuses new sessions so a
// connection that finished dialing during shutdown cannot outlive it.
func (m *Manager) register(sess *liveSession) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closing {
		return errManagerClosing
	}

	m.sessions[sess.id] = sess
	m.pruneClosedLocked()

	return nil
}

// registerOrShutdown registers sess and tears it down again when the manager is closing.
func (m *Manager) registerOrShutdown(sess *liveSession) error {
	if err := m.register(sess); err != nil {
		sess.finish()
		return err
	}

	return nil
}

// pruneClosedLocked evicts the oldest terminated sessions beyond maxClosedSessions. Sessions that
// are merely disconnected (MQTT mid-reconnect) are never evicted.
func (m *Manager) pruneClosedLocked() {
	var closed []*liveSession
	for _, s := range m.sessions {
		if s.isClosed() {
			closed = append(closed, s)
		}
	}

	if len(closed) <= maxClosedSessions {
		return
	}

	sort.Slice(closed, func(i, j int) bool {
		return closed[i].info.StartedAt.Before(closed[j].info.StartedAt)
	})

	for _, s := range closed[:len(closed)-maxClosedSessions] {
		delete(m.sessions, s.id)
	}
}

func (m *Manager) getLive(sessionID string) (*liveSession, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	s, ok := m.sessions[sessionID]
	if !ok {
		return nil, fmt.Errorf("session %q not found", sessionID)
	}

	return s, nil
}

// GetSession returns the current state and event buffer of a session.
func (m *Manager) GetSession(sessionID string) (domain.StreamSession, error) {
	sess, err := m.getLive(sessionID)
	if err != nil {
		return domain.StreamSession{}, err
	}

	return sess.snapshot(), nil
}

// GetSessionSince is GetSession limited to the events logged after the first sinceCount ones, so
// a poller that already holds the earlier events does not re-receive the whole log every tick.
func (m *Manager) GetSessionSince(sessionID string, sinceCount int) (domain.StreamSession, error) {
	sess, err := m.getLive(sessionID)
	if err != nil {
		return domain.StreamSession{}, err
	}

	return sess.snapshotSince(sinceCount), nil
}

// Disconnect closes a live WebSocket, SSE, Socket.IO, or MQTT connection. It is idempotent.
func (m *Manager) Disconnect(sessionID string) (domain.StreamSession, error) {
	sess, err := m.getLive(sessionID)
	if err != nil {
		return domain.StreamSession{}, err
	}

	sess.shutdown()

	return sess.snapshot(), nil
}

// CloseAll disconnects every session in parallel during app shutdown and refuses new ones.
func (m *Manager) CloseAll() {
	m.mu.Lock()
	m.closing = true
	all := make([]*liveSession, 0, len(m.sessions))
	for _, s := range m.sessions {
		all = append(all, s)
	}

	m.mu.Unlock()

	var wg sync.WaitGroup
	for _, s := range all {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.shutdown()
		}()
	}

	wg.Wait()
}

// newHTTPClient builds the HTTP client shared by SSE and the WebSocket dialers. It honours the
// configured proxy mode (none, custom + bypass, or system) and verifies certificates unless told otherwise.
func newHTTPClient(opts ConnectOptions) (*http.Client, error) {
	transport := &http.Transport{
		ResponseHeaderTimeout: 10 * time.Second,
	}

	proxyFn, err := httpx.ProxyFuncForOptions(opts.ProxyOff, opts.ProxyURL, opts.ProxyBypass)
	if err != nil {
		return nil, err
	}

	if proxyFn != nil {
		transport.Proxy = func(r *http.Request) (*url.URL, error) {
			return proxyFn(r.URL)
		}
	} else if !opts.ProxyOff {
		transport.Proxy = httpx.SystemProxy
	}

	if opts.InsecureTLS {
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec // explicit user toggle
	}

	return &http.Client{Transport: transport}, nil
}

func toHTTPHeader(headers map[string]string) http.Header {
	hdr := make(http.Header, len(headers))
	for k, v := range headers {
		hdr.Set(k, v)
	}

	return hdr
}

// ConnectWebSocket dials a WS/WSS endpoint and pumps incoming frames until disconnected.
func (m *Manager) ConnectWebSocket(ctx context.Context, rawURL string, headers map[string]string) (domain.StreamSession, error) {
	return m.ConnectWebSocketWithOptions(ctx, rawURL, headers, ConnectOptions{})
}

// ConnectWebSocketWithOptions is ConnectWebSocket with subprotocol and TLS options.
func (m *Manager) ConnectWebSocketWithOptions(
	ctx context.Context,
	rawURL string,
	headers map[string]string,
	opts ConnectOptions,
) (domain.StreamSession, error) {
	dialCtx, dialCancel := context.WithTimeout(ctx, 10*time.Second)
	defer dialCancel()

	client, err := newHTTPClient(opts)
	if err != nil {
		return domain.StreamSession{}, fmt.Errorf("websocket proxy: %w", err)
	}
	defer client.CloseIdleConnections()

	conn, _, err := websocket.Dial(dialCtx, rawURL, &websocket.DialOptions{
		HTTPClient:   client,
		HTTPHeader:   toHTTPHeader(headers),
		Subprotocols: opts.Subprotocols,
	})
	if err != nil {
		return domain.StreamSession{}, fmt.Errorf("websocket dial: %w", err)
	}

	conn.SetReadLimit(maxFrameBytes)

	sessionCtx, cancel := context.WithCancel(context.Background())
	sess := newSession(domain.ProtocolWebSocket, "ws", rawURL, "Connected to "+rawURL, cancel)
	sess.wsConn = conn

	if err := m.registerOrShutdown(sess); err != nil {
		return domain.StreamSession{}, err
	}

	go sess.pumpFrames(sessionCtx, conn, 0, sess.handleWebSocketFrame)

	return sess.snapshot(), nil
}

// handleWebSocketFrame logs one incoming frame; binary frames are shown as base64 with their size.
func (s *liveSession) handleWebSocketFrame(typ websocket.MessageType, data []byte) bool {
	if typ == websocket.MessageBinary {
		s.record(domain.DirIncoming, "binary", describeBinary(data))
		return false
	}

	s.record(domain.DirIncoming, "message", string(data))

	return false
}

// describeBinary renders a non-text payload as a size marker plus base64.
func describeBinary(data []byte) string {
	return fmt.Sprintf("[binary, %d bytes, base64] %s", len(data), base64.StdEncoding.EncodeToString(data))
}

// SendWebSocket sends a text frame over an active WebSocket session.
func (m *Manager) SendWebSocket(ctx context.Context, sessionID string, payload string) (domain.StreamSession, error) {
	return m.sendWebSocket(ctx, sessionID, websocket.MessageText, []byte(payload), "message", payload)
}

// SendWebSocketBinary sends a binary frame; payloadBase64 is the standard base64 encoding of the bytes.
func (m *Manager) SendWebSocketBinary(ctx context.Context, sessionID string, payloadBase64 string) (domain.StreamSession, error) {
	raw, err := base64.StdEncoding.DecodeString(payloadBase64)
	if err != nil {
		return domain.StreamSession{}, fmt.Errorf("binary payload must be base64: %w", err)
	}

	return m.sendWebSocket(ctx, sessionID, websocket.MessageBinary, raw, "binary", describeBinary(raw))
}

func (m *Manager) sendWebSocket(
	ctx context.Context,
	sessionID string,
	typ websocket.MessageType,
	payload []byte,
	eventType string,
	logged string,
) (domain.StreamSession, error) {
	sess, err := m.getLive(sessionID)
	if err != nil {
		return domain.StreamSession{}, err
	}

	conn, err := sess.acquireConn("websocket")
	if err != nil {
		return domain.StreamSession{}, err
	}

	if err := writeFrame(ctx, conn, typ, payload); err != nil {
		return domain.StreamSession{}, err
	}

	sess.record(domain.DirOutgoing, eventType, logged)

	return sess.snapshot(), nil
}
