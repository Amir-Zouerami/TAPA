package realtime

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/coder/websocket"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// Engine.IO v4 packet types (first character of every WebSocket text frame).
const (
	eioOpen    = '0'
	eioClose   = '1'
	eioPing    = '2'
	eioPong    = '3'
	eioMessage = '4'
)

// Socket.IO packet types (second character of an Engine.IO "message" frame).
const (
	sioConnect      = '0'
	sioDisconnect   = '1'
	sioEvent        = '2'
	sioAck          = '3'
	sioConnectError = '4'
	sioBinaryEvent  = '5'
	sioBinaryAck    = '6'
)

// socketIOEndpoint converts a user supplied http(s)/ws(s) URL into the Engine.IO v4 WebSocket endpoint.
// A bare host or an existing path is kept; "/socket.io/" is appended when no path is given.
func socketIOEndpoint(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("invalid Socket.IO URL %q (expected e.g. http://localhost:3000)", raw)
	}

	switch strings.ToLower(u.Scheme) {
	case "http", "ws":
		u.Scheme = "ws"
	case "https", "wss":
		u.Scheme = "wss"
	default:
		return "", fmt.Errorf("unsupported Socket.IO URL scheme %q", u.Scheme)
	}

	if u.Path == "" || u.Path == "/" {
		u.Path = "/socket.io/"
	}

	q := u.Query()
	q.Set("EIO", "4")
	q.Set("transport", "websocket")
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// ConnectSocketIO opens a Socket.IO v4 session (Engine.IO over WebSocket) to namespace (default "/"),
// optionally sending authJSON as the connect payload, and logs incoming events.
func (m *Manager) ConnectSocketIO(
	ctx context.Context,
	rawURL string,
	namespace string,
	authJSON string,
	headers map[string]string,
) (domain.StreamSession, error) {
	return m.ConnectSocketIOWithOptions(ctx, rawURL, namespace, authJSON, headers, ConnectOptions{})
}

// ConnectSocketIOWithOptions is ConnectSocketIO with TLS options.
func (m *Manager) ConnectSocketIOWithOptions(
	ctx context.Context,
	rawURL string,
	namespace string,
	authJSON string,
	headers map[string]string,
	opts ConnectOptions,
) (domain.StreamSession, error) {
	endpoint, err := socketIOEndpoint(rawURL)
	if err != nil {
		return domain.StreamSession{}, err
	}

	ns := normalizeNamespace(namespace)
	if strings.TrimSpace(authJSON) != "" && !json.Valid([]byte(authJSON)) {
		return domain.StreamSession{}, fmt.Errorf("auth payload must be valid JSON")
	}

	dialCtx, dialCancel := context.WithTimeout(ctx, 10*time.Second)
	defer dialCancel()

	client, err := newHTTPClient(opts)
	if err != nil {
		return domain.StreamSession{}, fmt.Errorf("socket.io proxy: %w", err)
	}
	defer client.CloseIdleConnections()

	conn, _, err := websocket.Dial(dialCtx, endpoint, &websocket.DialOptions{
		HTTPClient: client,
		HTTPHeader: toHTTPHeader(headers),
	})
	if err != nil {
		return domain.StreamSession{}, fmt.Errorf("socket.io dial: %w%s", err, pathHint(endpoint))
	}

	conn.SetReadLimit(maxFrameBytes)

	// Handshake: Engine.IO "open" packet, then Socket.IO CONNECT for the namespace; wait for the ack.
	liveness, err := socketIOHandshake(dialCtx, conn, ns, authJSON)
	if err != nil {
		_ = conn.Close(websocket.StatusNormalClosure, "")
		return domain.StreamSession{}, fmt.Errorf("%w%s", err, pathHint(endpoint))
	}

	label := rawURL
	if ns != "" {
		label += " " + ns
	}

	sessionCtx, cancel := context.WithCancel(context.Background())
	sess := newSession(domain.ProtocolSocketIO, "sio", label, "Connected to "+label, cancel)
	sess.wsConn = conn
	sess.sioNS = ns
	sess.sioLiveness = liveness

	if err := m.registerOrShutdown(sess); err != nil {
		return domain.StreamSession{}, err
	}

	pump := &sioPump{ctx: sessionCtx, sess: sess, conn: conn, ns: ns}
	go sess.pumpFrames(sessionCtx, conn, liveness, pump.handle)

	return sess.snapshot(), nil
}

// normalizeNamespace maps user input to the wire form: "" for the default namespace, else "/name".
func normalizeNamespace(namespace string) string {
	ns := strings.TrimSpace(namespace)
	if ns != "" && !strings.HasPrefix(ns, "/") {
		ns = "/" + ns
	}

	if ns == "/" {
		return ""
	}

	return ns
}

// pathHint explains how the URL path is interpreted when it is not the default Engine.IO path.
func pathHint(endpoint string) string {
	u, err := url.Parse(endpoint)
	if err != nil || u.Path == "/socket.io/" {
		return ""
	}

	return fmt.Sprintf(" (the URL path %q is used as the Engine.IO path; enter a namespace in the namespace field instead)", u.Path)
}

// socketIOHandshake performs the Engine.IO open + Socket.IO CONNECT exchange and returns the
// maximum silence tolerated from the server (pingInterval + pingTimeout) for dead-peer detection.
func socketIOHandshake(ctx context.Context, conn *websocket.Conn, ns, authJSON string) (time.Duration, error) {
	liveness := 45 * time.Second

	_, data, err := conn.Read(ctx)
	if err != nil {
		return 0, fmt.Errorf("socket.io handshake: %w", err)
	}

	if len(data) == 0 || data[0] != eioOpen {
		return 0, fmt.Errorf("socket.io handshake: unexpected first packet %q", string(data))
	}

	var open struct {
		PingInterval int `json:"pingInterval"`
		PingTimeout  int `json:"pingTimeout"`
	}

	if json.Unmarshal(data[1:], &open) == nil && open.PingInterval > 0 {
		liveness = time.Duration(open.PingInterval+open.PingTimeout) * time.Millisecond
	}

	connect := string([]byte{eioMessage, sioConnect})
	if ns != "" {
		connect += ns + ","
	}

	if strings.TrimSpace(authJSON) != "" {
		connect += strings.TrimSpace(authJSON)
	}

	if err := writeFrame(ctx, conn, websocket.MessageText, []byte(connect)); err != nil {
		return 0, err
	}

	return liveness, awaitNamespaceAck(ctx, conn, ns)
}

// awaitNamespaceAck reads until the server confirms (or refuses) the namespace CONNECT. The
// default namespace replies "40{...}" (or bare "40"); a named one replies "40/ns,{...}".
func awaitNamespaceAck(ctx context.Context, conn *websocket.Conn, ns string) error {
	connectPrefix := string([]byte{eioMessage, sioConnect})
	errorPrefix := string([]byte{eioMessage, sioConnectError})

	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return fmt.Errorf("socket.io connect: %w", err)
		}

		pkt := string(data)
		switch {
		case pkt == string(rune(eioPing)):
			if err := writeFrame(ctx, conn, websocket.MessageText, []byte{eioPong}); err != nil {
				return fmt.Errorf("socket.io connect: %w", err)
			}
		case strings.HasPrefix(pkt, connectPrefix) && namespaceMatches(pkt[2:], ns):
			return nil
		case strings.HasPrefix(pkt, errorPrefix) && namespaceMatches(pkt[2:], ns):
			return fmt.Errorf("socket.io connection refused: %s", pkt[2:])
		}
	}
}

func namespaceMatches(rest, ns string) bool {
	if ns == "" {
		return !strings.HasPrefix(rest, "/")
	}

	return strings.HasPrefix(rest, ns+",") || rest == ns
}

// stripNamespace removes the "/ns," prefix of a packet body. ok is false when the packet belongs
// to another namespace.
func stripNamespace(body, ns string) (rest string, ok bool) {
	if ns == "" {
		return body, !strings.HasPrefix(body, "/")
	}

	if rest, found := strings.CutPrefix(body, ns+","); found {
		return rest, true
	}

	return "", body == ns
}

// parseSocketArgs decodes "<ackId>[json array]" into the optional ack id and the array items.
func parseSocketArgs(body string) (ackID string, items []json.RawMessage, ok bool) {
	trimmed := strings.TrimLeft(body, "0123456789")
	ackID = body[:len(body)-len(trimmed)]

	if err := json.Unmarshal([]byte(trimmed), &items); err != nil {
		return "", nil, false
	}

	return ackID, items, true
}

func joinArgs(items []json.RawMessage) string {
	args := make([]string, 0, len(items))
	for _, item := range items {
		args = append(args, string(item))
	}

	return strings.Join(args, "\n")
}

// parseSocketIOEvent decodes the payload of a Socket.IO EVENT packet ("2[...]" with optional "/ns,").
func parseSocketIOEvent(body, ns string) (event string, data string, ackID string, ok bool) {
	rest, inNS := stripNamespace(body, ns)
	if !inNS {
		return "", "", "", false
	}

	ackID, items, parsed := parseSocketArgs(rest)
	if !parsed || len(items) == 0 {
		return "", "", "", false
	}

	if err := json.Unmarshal(items[0], &event); err != nil {
		return "", "", "", false
	}

	return event, joinArgs(items[1:]), ackID, true
}

// parseSocketIOAck decodes an ACK packet body ("<id>[args]" with optional "/ns,").
func parseSocketIOAck(body, ns string) (ackID string, data string, ok bool) {
	rest, inNS := stripNamespace(body, ns)
	if !inNS {
		return "", "", false
	}

	ackID, items, parsed := parseSocketArgs(rest)
	if !parsed || ackID == "" {
		return "", "", false
	}

	return ackID, joinArgs(items), true
}

// pendingBinary is a binary EVENT/ACK header waiting for its attachment frames.
type pendingBinary struct {
	ack       bool
	eventType string
	data      string
	ackID     string
	remaining int
	sizes     []string
}

// sioPump handles the frames of one Socket.IO session.
type sioPump struct {
	ctx     context.Context
	sess    *liveSession
	conn    *websocket.Conn
	ns      string
	pending *pendingBinary
}

// handle processes one frame; it is the frameHandler of the Socket.IO session.
func (p *sioPump) handle(typ websocket.MessageType, data []byte) bool {
	if typ == websocket.MessageBinary {
		p.collectAttachment(data)
		return false
	}

	if len(data) == 0 {
		return false
	}

	switch data[0] {
	case eioPing:
		return p.write([]byte{eioPong})
	case eioClose:
		p.sess.record(domain.DirSystem, "close", "Server closed the Engine.IO session")
		return true
	case eioMessage:
		if len(data) < 2 {
			return false
		}

		return p.handlePacket(data[1], string(data[2:]))
	}

	return false
}

// write sends a text frame and reports true (stop) when the peer cannot be written to.
func (p *sioPump) write(payload []byte) bool {
	if err := writeFrame(p.ctx, p.conn, websocket.MessageText, payload); err != nil {
		p.sess.failIfOpen(err)
		return true
	}

	return false
}

func (p *sioPump) handlePacket(kind byte, body string) bool {
	switch kind {
	case sioEvent:
		if name, payload, ackID, ok := parseSocketIOEvent(body, p.ns); ok {
			p.sess.record(domain.DirIncoming, name, payload)
			return p.autoAck(ackID)
		}
	case sioAck:
		if ackID, payload, ok := parseSocketIOAck(body, p.ns); ok {
			p.sess.record(domain.DirIncoming, "ack", "#"+ackID+" "+payload)
		}
	case sioBinaryEvent, sioBinaryAck:
		p.startBinary(kind == sioBinaryAck, body)
	case sioDisconnect:
		if _, mine := stripNamespace(body, p.ns); mine {
			p.sess.record(domain.DirSystem, "close", "Namespace disconnected by server")
			return true
		}
	case sioConnectError:
		if rest, mine := stripNamespace(body, p.ns); mine {
			p.sess.setError(rest)
			p.sess.record(domain.DirSystem, "error", rest)
			return true
		}
	}

	return false
}

// autoAck answers an event that requested an acknowledgement with an empty argument list.
func (p *sioPump) autoAck(ackID string) bool {
	if ackID == "" {
		return false
	}

	return p.write([]byte("43" + namespacePrefix(p.ns) + ackID + "[]"))
}

func namespacePrefix(ns string) string {
	if ns == "" {
		return ""
	}

	return ns + ","
}

// startBinary parses "<n>-[ns,][id]json" and waits for n attachment frames.
func (p *sioPump) startBinary(ack bool, body string) {
	countStr, rest, found := strings.Cut(body, "-")
	count, err := strconv.Atoi(countStr)
	if !found || err != nil || count < 0 || count > maxBinaryAttachments {
		return
	}

	pending := &pendingBinary{ack: ack, remaining: count}

	if ack {
		ackID, data, ok := parseSocketIOAck(rest, p.ns)
		if !ok {
			return
		}

		pending.eventType, pending.data, pending.ackID = "ack", "#"+ackID+" "+data, ackID
	} else {
		name, data, ackID, ok := parseSocketIOEvent(rest, p.ns)
		if !ok {
			return
		}

		pending.eventType, pending.data, pending.ackID = name, data, ackID
	}

	p.pending = pending
	if count == 0 {
		p.finishBinary()
	}
}

// maxBinaryAttachments bounds the attachments accepted per binary packet.
const maxBinaryAttachments = 32

func (p *sioPump) collectAttachment(data []byte) {
	if p.pending == nil {
		return
	}

	p.pending.sizes = append(p.pending.sizes, fmt.Sprintf("%d B", len(data)))
	p.pending.remaining--

	if p.pending.remaining == 0 {
		p.finishBinary()
	}
}

func (p *sioPump) finishBinary() {
	pending := p.pending
	p.pending = nil

	data := pending.data + "\n[binary attachments: " + strings.Join(pending.sizes, ", ") + "]"
	p.sess.record(domain.DirIncoming, pending.eventType, data)

	if !pending.ack {
		p.autoAck(pending.ackID)
	}
}

// sendSocketIODisconnect tells the server the namespace is being left on purpose, so it logs a
// client disconnect instead of a transport error. Best effort.
func (s *liveSession) sendSocketIODisconnect(conn *websocket.Conn) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	_ = conn.Write(ctx, websocket.MessageText, []byte("41"+namespacePrefix(s.sioNS)))
}

// EmitSocketIO sends an event with an optional JSON (or plain string) argument over an active session.
func (m *Manager) EmitSocketIO(ctx context.Context, sessionID, event, payload string) (domain.StreamSession, error) {
	return m.emitSocketIO(ctx, sessionID, event, payload, false)
}

// EmitSocketIOWithAck is EmitSocketIO that also requests an acknowledgement; the server's reply is
// logged as an incoming "ack" event carrying the same id.
func (m *Manager) EmitSocketIOWithAck(ctx context.Context, sessionID, event, payload string) (domain.StreamSession, error) {
	return m.emitSocketIO(ctx, sessionID, event, payload, true)
}

func (m *Manager) emitSocketIO(ctx context.Context, sessionID, event, payload string, wantAck bool) (domain.StreamSession, error) {
	sess, err := m.getLive(sessionID)
	if err != nil {
		return domain.StreamSession{}, err
	}

	if strings.TrimSpace(event) == "" {
		return domain.StreamSession{}, fmt.Errorf("event name is required")
	}

	conn, err := sess.acquireConn("socket.io")
	if err != nil {
		return domain.StreamSession{}, err
	}

	ackID := ""
	if wantAck {
		sess.mu.Lock()
		sess.sioAckSeq++
		ackID = strconv.Itoa(sess.sioAckSeq)
		sess.mu.Unlock()
	}

	arr, err := encodeEventArgs(event, payload)
	if err != nil {
		return domain.StreamSession{}, err
	}

	frame := "42" + namespacePrefix(sess.sioNS) + ackID + arr
	if err := writeFrame(ctx, conn, websocket.MessageText, []byte(frame)); err != nil {
		return domain.StreamSession{}, err
	}

	logged := event
	if ackID != "" {
		logged += " (ack #" + ackID + ")"
	}

	sess.record(domain.DirOutgoing, logged, payload)

	return sess.snapshot(), nil
}

// encodeEventArgs builds the JSON array ["event", payload]; non-JSON payloads are sent as strings.
func encodeEventArgs(event, payload string) (string, error) {
	name, err := json.Marshal(event)
	if err != nil {
		return "", err
	}

	items := []json.RawMessage{name}
	if strings.TrimSpace(payload) != "" {
		if json.Valid([]byte(payload)) {
			items = append(items, json.RawMessage(payload))
		} else {
			str, _ := json.Marshal(payload)
			items = append(items, str)
		}
	}

	arr, err := json.Marshal(items)
	if err != nil {
		return "", err
	}

	return string(arr), nil
}
