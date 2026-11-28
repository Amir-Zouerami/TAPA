package realtime

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

const (
	// maxSSELineBytes bounds a single SSE line.
	maxSSELineBytes = 1 << 20

	// maxSSEEventBytes bounds the data accumulated for one SSE event.
	maxSSEEventBytes = 1 << 20

	// maxSSEReconnects is how many consecutive failed reconnection attempts end the session.
	maxSSEReconnects = 5

	// maxSSERetry caps a server-requested reconnection delay so a hostile "retry:" cannot park the
	// session for hours.
	maxSSERetry = 60 * time.Second
)

// sseDefaultRetry is the reconnection delay used until the server sends a "retry:" field. It is a
// variable so tests can shorten it.
var sseDefaultRetry = 3 * time.Second

// ConnectSSE opens an HTTP Server-Sent Events stream and captures events until closed.
func (m *Manager) ConnectSSE(ctx context.Context, rawURL string, headers map[string]string) (domain.StreamSession, error) {
	return m.ConnectSSEWithOptions(ctx, rawURL, headers, ConnectOptions{})
}

// ConnectSSEWithOptions is ConnectSSE with a configurable method/body (POST-style SSE) and TLS options.
func (m *Manager) ConnectSSEWithOptions(
	ctx context.Context,
	rawURL string,
	headers map[string]string,
	opts ConnectOptions,
) (domain.StreamSession, error) {
	sessionCtx, cancel := context.WithCancel(context.Background())

	method := strings.ToUpper(strings.TrimSpace(opts.Method))
	if method == "" {
		method = http.MethodGet
	}

	var body io.Reader
	if opts.Body != "" {
		body = strings.NewReader(opts.Body)
	}

	client, err := newHTTPClient(opts)
	if err != nil {
		cancel()
		return domain.StreamSession{}, fmt.Errorf("sse proxy: %w", err)
	}

	// open performs one connection attempt. A reconnect re-sends the body and the id of the last
	// event received, so the server can resume where the stream broke off.
	open := func(connectCtx context.Context, lastEventID string) (*http.Response, error) {
		var reqBody io.Reader
		if body != nil {
			reqBody = strings.NewReader(opts.Body)
		}

		req, err := http.NewRequestWithContext(sessionCtx, method, rawURL, reqBody)
		if err != nil {
			return nil, err
		}

		req.Header.Set("Accept", "text/event-stream")
		req.Header.Set("Cache-Control", "no-cache")

		for k, v := range headers {
			req.Header.Set(k, v)
		}

		if lastEventID != "" {
			req.Header.Set("Last-Event-ID", lastEventID)
		}

		return doSSERequest(connectCtx, cancel, client, req)
	}

	resp, err := open(ctx, "")
	if err != nil {
		cancel()
		return domain.StreamSession{}, err
	}

	sess := newSession(domain.ProtocolSSE, "sse", rawURL, "Streaming events from "+rawURL, cancel)
	if err := m.registerOrShutdown(sess); err != nil {
		_ = resp.Body.Close()
		return domain.StreamSession{}, err
	}

	go sess.runSSE(sessionCtx, resp, method == http.MethodGet, open)

	return sess.snapshot(), nil
}

// doSSERequest performs the request and validates that the response is an event stream. The
// caller's ctx only governs the connect phase; afterwards the stream lives until Disconnect.
func doSSERequest(ctx context.Context, cancelSession context.CancelFunc, client *http.Client, req *http.Request) (*http.Response, error) {
	stopWatch := context.AfterFunc(ctx, cancelSession)
	resp, err := client.Do(req)
	stopWatch()

	if err != nil {
		return nil, fmt.Errorf("sse connect: %w", err)
	}

	if resp.StatusCode >= 400 {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("sse returned HTTP %d", resp.StatusCode)
	}

	if resp.StatusCode != http.StatusOK {
		// 204 means "do not reconnect"; other 2xx/3xx codes are not event streams either.
		_ = resp.Body.Close()
		return nil, fmt.Errorf("sse returned HTTP %d (expected 200 with a text/event-stream body)", resp.StatusCode)
	}

	mediaType, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if mediaType != "text/event-stream" {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("sse server answered with content type %q, expected text/event-stream", resp.Header.Get("Content-Type"))
	}

	return resp, nil
}

// runSSE pumps the stream and, when it ends without the user closing it, reconnects the way
// browsers do: after the server's "retry:" delay (default 3 s), sending Last-Event-ID. Several
// failed attempts in a row end the session.
//
// Only GET streams reconnect (re-sending a POST could repeat a side effect), and only when the
// stream broke abnormally or the server showed it supports resuming with an "id:" or "retry:"
// field. A plain clean close, such as the end of a finished response, simply ends the session.
func (s *liveSession) runSSE(
	ctx context.Context,
	resp *http.Response,
	mayReconnect bool,
	open func(context.Context, string) (*http.Response, error),
) {
	defer s.finish()

	var parser sseParser

	for failures := 0; ; {
		received, readErr := s.pumpSSE(resp.Body, &parser)
		_ = resp.Body.Close()

		if ctx.Err() != nil || s.isClosed() {
			return
		}

		if received {
			failures = 0
		}

		resumable := readErr != nil || parser.lastID != "" || parser.retry > 0
		if !mayReconnect || !resumable {
			if readErr != nil {
				s.failIfOpen(readErr)
			} else {
				s.record(domain.DirSystem, "close", "Stream closed by server")
			}

			return
		}

		reason := "Stream closed by server"
		if readErr != nil {
			reason = "Stream interrupted: " + readErr.Error()
		}

		// Reconnect until an attempt succeeds or the budget of consecutive failures runs out.
		for {
			if failures >= maxSSEReconnects {
				s.record(domain.DirSystem, "close", reason+"; gave up reconnecting")
				return
			}

			delay := parser.retryDelay()
			s.record(domain.DirSystem, "reconnect", fmt.Sprintf("%s; reconnecting in %s", reason, delay.Round(time.Millisecond)))

			select {
			case <-ctx.Done():
				return
			case <-time.After(delay):
			}

			next, err := open(ctx, parser.lastID)
			if err == nil {
				resp = next

				s.record(domain.DirSystem, "open", "Reconnected")

				break
			}

			if ctx.Err() != nil {
				return
			}

			failures++
			reason = "Reconnect failed: " + err.Error()
		}
	}
}

// pumpSSE reads one connection's events into the log. It reports whether any event arrived and
// the read error, if the stream ended abnormally.
func (s *liveSession) pumpSSE(body io.Reader, parser *sseParser) (received bool, err error) {
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 0, 64*1024), maxSSELineBytes)
	scanner.Split(splitSSELines)

	for scanner.Scan() {
		ev, ready := parser.feed(scanner.Text())
		if !ready {
			continue
		}

		received = true

		s.record(domain.DirIncoming, ev.eventType, ev.data)
	}

	return received, scanner.Err()
}

// splitSSELines splits on CRLF, LF or a lone CR. A trailing line without terminator is dropped:
// the SSE spec discards incomplete input at end of stream.
func splitSSELines(data []byte, atEOF bool) (advance int, token []byte, err error) {
	i := bytes.IndexAny(data, "\r\n")
	if i < 0 {
		return 0, nil, nil
	}

	if data[i] == '\n' {
		return i + 1, data[:i], nil
	}

	// A CR may be the first half of CRLF; wait for the next byte unless the stream ended.
	if i+1 == len(data) && !atEOF {
		return 0, nil, nil
	}

	if i+1 < len(data) && data[i+1] == '\n' {
		return i + 2, data[:i], nil
	}

	return i + 1, data[:i], nil
}

type sseEvent struct {
	eventType string
	data      string
}

// sseParser assembles events from SSE lines following the WHATWG event-stream rules.
type sseParser struct {
	eventType string
	lines     []string
	bytes     int
	truncated bool

	// idBuf/idSet hold an "id:" field until its event is dispatched.
	idBuf string
	idSet bool

	// lastID and retry persist across events (and reconnections) per the WHATWG rules.
	lastID string
	retry  time.Duration
}

// retryDelay is how long to wait before reconnecting.
func (p *sseParser) retryDelay() time.Duration {
	if p.retry > 0 {
		return min(p.retry, maxSSERetry)
	}

	return sseDefaultRetry
}

// feed consumes one line (without terminator) and returns an event when a blank line completes one.
func (p *sseParser) feed(line string) (sseEvent, bool) {
	if line == "" {
		return p.dispatch()
	}

	if strings.HasPrefix(line, ":") {
		return sseEvent{}, false
	}

	field, value, _ := strings.Cut(line, ":")
	value = strings.TrimPrefix(value, " ")

	switch field {
	case "event":
		p.eventType = value
	case "data":
		p.addData(value)
	case "id":
		// An id containing NUL is ignored by the spec.
		if !strings.Contains(value, "\x00") {
			p.idBuf, p.idSet = value, true
		}
	case "retry":
		if ms, err := strconv.ParseUint(value, 10, 32); err == nil {
			p.retry = time.Duration(ms) * time.Millisecond
		}
	}

	return sseEvent{}, false
}

func (p *sseParser) addData(value string) {
	if p.bytes+len(value) > maxSSEEventBytes {
		p.truncated = true
		return
	}

	p.lines = append(p.lines, value)
	p.bytes += len(value) + 1
}

func (p *sseParser) dispatch() (sseEvent, bool) {
	defer p.reset()

	if p.idSet {
		p.lastID = p.idBuf
	}

	if len(p.lines) == 0 && !p.truncated {
		return sseEvent{}, false
	}

	data := strings.Join(p.lines, "\n")
	if p.truncated {
		data += "\n[truncated: event data exceeded the size limit]"
	}

	eventType := p.eventType
	if eventType == "" {
		eventType = "message"
	}

	return sseEvent{eventType: eventType, data: data}, true
}

func (p *sseParser) reset() {
	p.eventType = ""
	p.lines = nil
	p.bytes = 0
	p.truncated = false
	p.idBuf, p.idSet = "", false
}
