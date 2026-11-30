package proxycapture

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

const (
	maxCapturedEntries = 300
	maxBodyCapture     = 64 * 1024
)

// Server provides a local HTTP forward capture proxy on 127.0.0.1 for recording
// live CLI, backend, or browser HTTP traffic into TAPA collections.
type Server struct {
	opMu        sync.Mutex
	mu          sync.RWMutex
	running     bool
	port        int
	baseURL     string
	entries     []domain.CapturedTrafficEntry
	httpSrv     *http.Server
	client      *http.Client
	activeConns map[net.Conn]struct{}
}

// New creates an idle local HTTP capture proxy.
func New() *Server {
	return &Server{
		activeConns: make(map[net.Conn]struct{}),
		client: &http.Client{
			Timeout: 30 * time.Second,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

// Start binds 127.0.0.1:port (0 picks an ephemeral free port, negative defaults to 8888).
func (s *Server) Start(port int) (domain.CaptureProxyStatus, error) {
	s.opMu.Lock()
	defer s.opMu.Unlock()

	_ = s.stopLocked(context.Background())

	if port < 0 {
		port = 8888
	}

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return domain.CaptureProxyStatus{}, fmt.Errorf("listen proxy port %d: %w", port, err)
	}

	actualPort := ln.Addr().(*net.TCPAddr).Port

	srv := &http.Server{
		Handler:           http.HandlerFunc(s.handleProxy),
		ReadHeaderTimeout: 10 * time.Second,
	}

	s.mu.Lock()
	s.running = true
	s.port = actualPort
	s.baseURL = fmt.Sprintf("http://127.0.0.1:%d", actualPort)
	s.httpSrv = srv
	s.mu.Unlock()

	go func() {
		_ = srv.Serve(ln)
	}()

	return s.Status(), nil
}

// Stop shuts down the local HTTP capture proxy cleanly.
func (s *Server) Stop(ctx context.Context) error {
	s.opMu.Lock()
	defer s.opMu.Unlock()
	return s.stopLocked(ctx)
}

func (s *Server) stopLocked(ctx context.Context) error {
	s.mu.Lock()
	srv := s.httpSrv
	s.running = false
	s.httpSrv = nil
	conns := make([]net.Conn, 0, len(s.activeConns))
	for c := range s.activeConns {
		conns = append(conns, c)
	}

	s.activeConns = make(map[net.Conn]struct{})
	s.mu.Unlock()

	for _, c := range conns {
		_ = c.Close()
	}

	if srv != nil {
		shutCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutCtx); err != nil {
			_ = srv.Close()
			return err
		}
	}

	return nil
}

// Clear clears captured entries while keeping running state intact.
func (s *Server) Clear() domain.CaptureProxyStatus {
	s.mu.Lock()
	s.entries = nil
	s.mu.Unlock()
	return s.Status()
}

// Status returns the active proxy port and recorded traffic entries (newest first).
func (s *Server) Status() domain.CaptureProxyStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entries := append([]domain.CapturedTrafficEntry(nil), s.entries...)
	return domain.CaptureProxyStatus{
		Running: s.running,
		Port:    s.port,
		BaseURL: s.baseURL,
		Entries: entries,
	}
}

// SnapshotRequests converts captured entries matching ids (or all if ids is empty) into domain.Request items.
func (s *Server) SnapshotRequests(ids []string, collectionID string) []domain.Request {
	wanted := make(map[string]bool, len(ids))
	for _, id := range ids {
		wanted[id] = true
	}

	s.mu.RLock()
	entries := append([]domain.CapturedTrafficEntry(nil), s.entries...)
	s.mu.RUnlock()

	now := time.Now().UTC()
	out := make([]domain.Request, 0, len(entries))
	for i, e := range entries {
		if len(wanted) > 0 && !wanted[e.ID] {
			continue
		}

		if e.Method == "CONNECT" {
			continue
		}

		bodyFmt := inferCapturedBodyFormat(e.Headers, e.Body)

		// Captured traffic carries live credentials (Authorization, cookies, tokens in URLs and
		// bodies). The in-memory capture stays raw for inspection, but anything promoted into a
		// saved request is scrubbed so credentials are never persisted by accident.
		req := redact.ScrubRequestSecrets(domain.Request{
			ID:              domain.NewID("req-"),
			CollectionID:    collectionID,
			Name:            fmt.Sprintf("%s %s", e.Method, e.URL),
			Method:          e.Method,
			URL:             e.URL,
			Headers:         append([]domain.KeyValue(nil), e.Headers...),
			Auth:            domain.AuthConfig{Type: domain.AuthInherit},
			BodyFormat:      bodyFmt,
			Body:            e.Body,
			TimeoutMs:       30000,
			FollowRedirects: true,
			MaxRedirects:    10,
			VerifySSL:       true,
			AutoEncodeURL:   true,
			Position:        i,
			UpdatedAt:       now,
		})
		req.Name = fmt.Sprintf("%s %s", e.Method, req.URL)

		out = append(out, req)
	}

	return out
}

// targetsSelf reports whether hostPort points back at this proxy's own listener (any loopback alias).
func (s *Server) targetsSelf(hostPort string) bool {
	s.mu.RLock()
	port := s.port
	s.mu.RUnlock()

	host, portStr, err := net.SplitHostPort(hostPort)
	if err != nil {
		host, portStr = hostPort, "80"
	}

	if portStr != fmt.Sprint(port) {
		return false
	}

	if strings.EqualFold(host, "localhost") {
		return true
	}

	ip := net.ParseIP(strings.Trim(host, "[]"))

	return ip != nil && (ip.IsLoopback() || ip.IsUnspecified())
}

func (s *Server) handleProxy(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodConnect {
		s.handleConnectTunnel(w, r)
		return
	}

	// A client configured to use this proxy always sends an absolute URI. An origin-form request
	// ("GET /path" + Host) means something is talking to the listener as if it were a web server,
	// e.g. a web page reaching loopback through DNS rebinding; forwarding it to the Host header
	// would turn the proxy into an SSRF relay, so refuse it.
	if !r.URL.IsAbs() {
		http.Error(w, "TAPA capture proxy: configure this address as an HTTP proxy; direct requests are not forwarded", http.StatusBadRequest)
		return
	}

	if scheme := strings.ToLower(r.URL.Scheme); scheme != "http" && scheme != "https" {
		http.Error(w, "unsupported proxy URL scheme", http.StatusBadRequest)
		return
	}

	if s.targetsSelf(r.URL.Host) {
		http.Error(w, "refusing to proxy a request to the capture proxy itself", http.StatusLoopDetected)
		return
	}

	start := time.Now()
	targetURL := r.URL.String()

	reqBodyBytes, _ := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	_ = r.Body.Close()

	outReq, err := http.NewRequestWithContext(r.Context(), r.Method, targetURL, bytes.NewReader(reqBodyBytes))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var capturedHeaders []domain.KeyValue
	for k, vals := range r.Header {
		lower := strings.ToLower(k)
		if lower == "proxy-connection" || lower == "proxy-authorization" || lower == "connection" || lower == "content-length" {
			continue
		}

		for _, v := range vals {
			outReq.Header.Add(k, v)
			capturedHeaders = append(capturedHeaders, domain.KeyValue{
				ID:      domain.NewID("hd-"),
				Key:     k,
				Value:   v,
				Enabled: true,
			})
		}
	}

	resp, err := s.client.Do(outReq)
	if err != nil {
		s.recordEntry(domain.CapturedTrafficEntry{
			ID:         domain.NewID("cap-"),
			Method:     domain.HTTPMethod(strings.ToUpper(r.Method)),
			URL:        targetURL,
			Headers:    capturedHeaders,
			Body:       truncateString(string(reqBodyBytes), maxBodyCapture),
			StatusCode: http.StatusBadGateway,
			DurationMs: float64(time.Since(start).Microseconds()) / 1000.0,
			CapturedAt: time.Now().UTC(),
		})
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	defer resp.Body.Close()

	respBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	for k, vals := range resp.Header {
		if strings.EqualFold(k, "Content-Length") || strings.EqualFold(k, "Transfer-Encoding") {
			continue
		}

		for _, v := range vals {
			w.Header().Add(k, v)
		}
	}

	w.WriteHeader(resp.StatusCode)
	_, _ = w.Write(respBytes)

	s.recordEntry(domain.CapturedTrafficEntry{
		ID:         domain.NewID("cap-"),
		Method:     domain.HTTPMethod(strings.ToUpper(r.Method)),
		URL:        targetURL,
		Headers:    capturedHeaders,
		Body:       truncateString(string(reqBodyBytes), maxBodyCapture),
		StatusCode: resp.StatusCode,
		DurationMs: float64(time.Since(start).Microseconds()) / 1000.0,
		SizeBytes:  int64(len(respBytes)),
		CapturedAt: time.Now().UTC(),
	})
}

func (s *Server) handleConnectTunnel(w http.ResponseWriter, r *http.Request) {
	if s.targetsSelf(r.Host) {
		http.Error(w, "refusing to tunnel to the capture proxy itself", http.StatusLoopDetected)
		return
	}

	start := time.Now()
	dstConn, err := net.DialTimeout("tcp", r.Host, 10*time.Second)
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}

	hj, ok := w.(http.Hijacker)
	if !ok {
		_ = dstConn.Close()
		http.Error(w, "hijacking not supported", http.StatusInternalServerError)
		return
	}

	clientConn, _, err := hj.Hijack()
	if err != nil {
		_ = dstConn.Close()
		return
	}

	_, _ = clientConn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))
	if !s.trackConnPairIfRunning(clientConn, dstConn) {
		_ = dstConn.Close()
		_ = clientConn.Close()
		return
	}

	s.recordEntry(domain.CapturedTrafficEntry{
		ID:         domain.NewID("cap-"),
		Method:     "CONNECT",
		URL:        r.Host,
		StatusCode: http.StatusOK,
		DurationMs: float64(time.Since(start).Microseconds()) / 1000.0,
		CapturedAt: time.Now().UTC(),
	})

	go func() {
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			_, _ = io.Copy(dstConn, clientConn)
			closeWriteIfTCP(dstConn)
		}()
		go func() {
			defer wg.Done()
			_, _ = io.Copy(clientConn, dstConn)
			closeWriteIfTCP(clientConn)
		}()
		wg.Wait()
		s.trackConn(clientConn, false)
		s.trackConn(dstConn, false)
		_ = dstConn.Close()
		_ = clientConn.Close()
	}()
}

func (s *Server) trackConnPairIfRunning(a, b net.Conn) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running {
		return false
	}

	s.activeConns[a] = struct{}{}
	s.activeConns[b] = struct{}{}
	return true
}

func (s *Server) trackConn(c net.Conn, add bool) {
	s.mu.Lock()
	if add {
		s.activeConns[c] = struct{}{}
	} else {
		delete(s.activeConns, c)
	}

	s.mu.Unlock()
}

func closeWriteIfTCP(c net.Conn) {
	if tcp, ok := c.(*net.TCPConn); ok {
		_ = tcp.CloseWrite()
	}
}

func inferCapturedBodyFormat(headers []domain.KeyValue, body string) domain.BodyFormat {
	if strings.TrimSpace(body) == "" {
		return domain.BodyNone
	}

	for _, h := range headers {
		if strings.EqualFold(h.Key, "content-type") {
			lower := strings.ToLower(h.Value)
			switch {
			case strings.Contains(lower, "json"):
				return domain.BodyJSON
			case strings.Contains(lower, "xml"):
				return domain.BodyXML
			case strings.Contains(lower, "x-www-form-urlencoded"):
				return domain.BodyURLEncoded
			}
		}
	}

	trimmed := strings.TrimSpace(body)
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
		return domain.BodyJSON
	}

	return domain.BodyRaw
}

func (s *Server) recordEntry(entry domain.CapturedTrafficEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries = append([]domain.CapturedTrafficEntry{entry}, s.entries...)
	if len(s.entries) > maxCapturedEntries {
		s.entries = s.entries[:maxCapturedEntries]
	}
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}

	return s[:maxLen]
}
