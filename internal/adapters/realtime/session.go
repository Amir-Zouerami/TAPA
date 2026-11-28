package realtime

import (
	"context"
	"fmt"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/coder/websocket"
	"github.com/eclipse/paho.golang/autopaho"
	"github.com/google/uuid"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

const (
	// maxEventsPerSession bounds the number of retained events per session.
	maxEventsPerSession = 500

	// maxEventDataBytes bounds a single stored event payload; longer payloads are cut with a marker.
	maxEventDataBytes = 256 << 10

	// maxSessionLogBytes bounds the total payload bytes retained per session log.
	maxSessionLogBytes = 8 << 20

	// maxClosedSessions is how many terminated sessions stay inspectable before the oldest are evicted.
	maxClosedSessions = 20

	// maxFrameBytes is the largest single WebSocket / Socket.IO frame accepted from a peer.
	maxFrameBytes = 10 << 20

	// writeTimeout bounds every individual write to a peer.
	writeTimeout = 5 * time.Second
)

// liveSession is one realtime connection plus its bounded event log.
//
// Field groups: immutable identity, shared state guarded by mu, then per-protocol transport state
// (also guarded by mu). "closed" means terminated for good; "info.Connected" may flip back and
// forth for MQTT while autopaho reconnects.
type liveSession struct {
	id       string
	protocol domain.RealtimeProtocol
	cancel   context.CancelFunc

	mu       sync.Mutex
	info     domain.StreamSession
	logBytes int
	closed   bool

	// WebSocket and Socket.IO transport.
	wsConn      *websocket.Conn
	sioNS       string        // Socket.IO namespace ("" = default "/")
	sioLiveness time.Duration // max silence tolerated from the Socket.IO server
	sioAckSeq   int           // last client-assigned Socket.IO ack id

	// MQTT transport.
	mqttConn *autopaho.ConnectionManager
	subs     subscriptionSet
	mqttUp   bool // true once the first connection was established
}

// newSession builds a connected session with its "open" system event already logged.
func newSession(
	protocol domain.RealtimeProtocol,
	idPrefix string,
	label string,
	openMessage string,
	cancel context.CancelFunc,
) *liveSession {
	id := idPrefix + "-" + uuid.NewString()[:8]
	now := time.Now().UTC()

	sess := &liveSession{
		id:       id,
		protocol: protocol,
		cancel:   cancel,
		info: domain.StreamSession{
			ID:        id,
			Protocol:  protocol,
			URL:       label,
			Connected: true,
			StartedAt: now,
		},
	}

	sess.record(domain.DirSystem, "open", openMessage)

	return sess
}

// record appends an event to the bounded log.
func (s *liveSession) record(dir domain.StreamDirection, eventType, data string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data = truncateUTF8(data, maxEventDataBytes)
	ev := domain.StreamEvent{
		ID:        uuid.NewString(),
		SessionID: s.id,
		Protocol:  s.protocol,
		Direction: dir,
		EventType: eventType,
		Data:      data,
		Timestamp: time.Now().UTC(),
	}

	s.info.Events = append(s.info.Events, ev)
	s.info.EventCount++
	s.logBytes += eventSize(ev)

	s.trimLogLocked()
}

// trimLogLocked drops the oldest events until both the count and byte caps hold. The surviving
// events are copied into a fresh backing array so dropped payload strings are not pinned.
func (s *liveSession) trimLogLocked() {
	drop := 0
	size := s.logBytes

	for len(s.info.Events)-drop > 1 &&
		(len(s.info.Events)-drop > maxEventsPerSession || size > maxSessionLogBytes) {
		size -= eventSize(s.info.Events[drop])
		drop++
	}

	if drop == 0 {
		return
	}

	kept := make([]domain.StreamEvent, len(s.info.Events)-drop, maxEventsPerSession+1)
	copy(kept, s.info.Events[drop:])

	s.info.Events = kept
	s.logBytes = size
}

func eventSize(ev domain.StreamEvent) int {
	return len(ev.Data) + len(ev.EventType) + 64
}

// truncateUTF8 cuts s to at most limit bytes on a rune boundary and appends a marker.
func truncateUTF8(s string, limit int) string {
	if len(s) <= limit {
		return s
	}

	cut := limit
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}

	return fmt.Sprintf("%s\n[truncated, %d bytes total]", s[:cut], len(s))
}

// snapshot returns a copy of the session state that is safe to hand to callers.
func (s *liveSession) snapshot() domain.StreamSession {
	s.mu.Lock()
	defer s.mu.Unlock()

	cp := s.info
	cp.Events = append([]domain.StreamEvent(nil), s.info.Events...)

	return cp
}

// snapshotSince returns the session state with only the events recorded after the first
// sinceCount events ever logged. Events are numbered 1..EventCount; the retained log holds the
// newest of them, so a caller that is too far behind simply gets everything still retained.
func (s *liveSession) snapshotSince(sinceCount int) domain.StreamSession {
	s.mu.Lock()
	defer s.mu.Unlock()

	cp := s.info

	fresh := s.info.EventCount - sinceCount
	if fresh < 0 {
		fresh = 0 // the caller is ahead of this session; treat it as fully caught up
	}

	if fresh > len(s.info.Events) {
		fresh = len(s.info.Events)
	}

	cp.Events = append([]domain.StreamEvent(nil), s.info.Events[len(s.info.Events)-fresh:]...)

	return cp
}

func (s *liveSession) isClosed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.closed
}

// setError stores the last error shown on the session.
func (s *liveSession) setError(msg string) {
	s.mu.Lock()
	s.info.Error = msg
	s.mu.Unlock()
}

// failIfOpen records a transport failure unless the session was already closed on purpose.
func (s *liveSession) failIfOpen(err error) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}

	s.info.Error = err.Error()
	s.mu.Unlock()

	s.record(domain.DirSystem, "close", err.Error())
}

// terminate marks the session finished and hands the transports to the caller for closing.
// first reports whether this call performed the transition.
func (s *liveSession) terminate() (conn *websocket.Conn, cm *autopaho.ConnectionManager, first bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	first = !s.closed
	s.closed = true
	s.info.Connected = false

	conn, s.wsConn = s.wsConn, nil
	cm, s.mqttConn = s.mqttConn, nil

	return conn, cm, first
}

// finish releases every resource of a session whose pump has ended (remote close, error, stop).
func (s *liveSession) finish() {
	conn, cm, _ := s.terminate()

	s.cancel()
	if conn != nil {
		_ = conn.Close(websocket.StatusNormalClosure, "")
	}

	if cm != nil {
		disconnectMQTT(cm)
	}
}

// shutdown is the user-initiated close. The transport is closed first (so the peer sees a proper
// close handshake) and only then is the session context cancelled. It reports whether this call
// was the one that closed the session.
func (s *liveSession) shutdown() bool {
	conn, cm, first := s.terminate()

	if cm != nil {
		disconnectMQTT(cm)
	}

	if conn != nil {
		if s.protocol == domain.ProtocolSocketIO {
			s.sendSocketIODisconnect(conn)
		}

		_ = conn.Close(websocket.StatusNormalClosure, "client disconnect")
	}

	s.cancel()

	if first {
		s.record(domain.DirSystem, "close", "Disconnected")
	}

	return first
}

// acquireConn returns the live WebSocket connection or a descriptive error.
func (s *liveSession) acquireConn(kind string) (*websocket.Conn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.info.Connected || s.wsConn == nil {
		return nil, fmt.Errorf("%s session is closed", kind)
	}

	return s.wsConn, nil
}

// acquireMQTT returns the live MQTT connection manager or a descriptive error.
func (s *liveSession) acquireMQTT() (*autopaho.ConnectionManager, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.info.Connected || s.mqttConn == nil {
		return nil, fmt.Errorf("mqtt session is closed")
	}

	return s.mqttConn, nil
}

// writeFrame writes one message with the standard per-write timeout.
func writeFrame(ctx context.Context, conn *websocket.Conn, typ websocket.MessageType, payload []byte) error {
	writeCtx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()

	return conn.Write(writeCtx, typ, payload)
}

// frameHandler processes one received frame and reports whether the pump should stop.
type frameHandler func(typ websocket.MessageType, data []byte) (stop bool)

// pumpFrames is the shared read loop of the WebSocket and Socket.IO sessions. idle > 0 bounds the
// silence tolerated between frames. Whatever way the loop ends, every resource is released.
func (s *liveSession) pumpFrames(ctx context.Context, conn *websocket.Conn, idle time.Duration, handle frameHandler) {
	defer s.finish()

	for {
		typ, data, err := readFrame(ctx, conn, idle)
		if err != nil {
			s.failIfOpen(err)
			return
		}

		if handle(typ, data) {
			return
		}
	}
}

func readFrame(ctx context.Context, conn *websocket.Conn, idle time.Duration) (websocket.MessageType, []byte, error) {
	if idle <= 0 {
		return conn.Read(ctx)
	}

	readCtx, cancel := context.WithTimeout(ctx, idle)
	defer cancel()

	return conn.Read(readCtx)
}
