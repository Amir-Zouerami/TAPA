// Package mockserver runs a local HTTP mock server backed by saved request examples.
package mockserver

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

const (
	maxLogEntries = 200
	maxLogPath    = 512
)

// Options configures one server run.
type Options struct {
	// CORS answers cross-origin requests permissively (any origin) and answers preflights. Any web
	// page the user visits can then read mock bodies, so turn it off when the mocks hold
	// realistic data. Start enables it.
	CORS bool
}

// Server provides a fast local HTTP mock server backed by saved TAPA RequestExamples.
type Server struct {
	opMu sync.Mutex // serialises Start/Stop

	mu         sync.RWMutex
	running    bool
	port       int
	baseURL    string
	routes     []mockRoute
	logs       []domain.MockRouteLog // oldest first, capped at maxLogEntries
	generation int                   // bumped per Start so late handlers of an old run cannot log into the new one
	httpSrv    *http.Server
}

// New creates an idle local mock server.
func New() *Server {
	return &Server{}
}

// Start compiles routes from requests & saved examples and starts listening on 127.0.0.1:port,
// with permissive CORS enabled.
func (s *Server) Start(port int, requests []domain.Request, examples []domain.RequestExample) (domain.MockServerStatus, error) {
	return s.StartWithOptions(port, requests, examples, Options{CORS: true})
}

// StartWithOptions is Start with explicit options.
func (s *Server) StartWithOptions(
	port int,
	requests []domain.Request,
	examples []domain.RequestExample,
	opts Options,
) (domain.MockServerStatus, error) {
	s.opMu.Lock()
	defer s.opMu.Unlock()

	_ = s.stopLocked(context.Background())

	if port < 0 {
		port = 4010
	}

	routes := compileRoutes(requests, examples)

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return domain.MockServerStatus{}, fmt.Errorf("listen mock port %d: %w", port, err)
	}

	actualPort := ln.Addr().(*net.TCPAddr).Port

	s.mu.Lock()
	s.generation++
	gen := s.generation

	srv := &http.Server{
		Handler:           s.handler(gen, opts),
		ReadHeaderTimeout: 5 * time.Second,
	}

	s.running = true
	s.port = actualPort
	s.baseURL = fmt.Sprintf("http://127.0.0.1:%d", actualPort)
	s.routes = routes
	s.logs = nil
	s.httpSrv = srv
	s.mu.Unlock()

	go func() {
		_ = srv.Serve(ln)
	}()

	return s.Status(), nil
}

// Stop shuts down the local HTTP mock server cleanly.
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
	s.mu.Unlock()

	if srv == nil {
		return nil
	}

	shutCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutCtx); err != nil {
		_ = srv.Close()
		return err
	}

	return nil
}

// Status returns the active port, route count, and recent hit logs (newest first).
func (s *Server) Status() domain.MockServerStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	logs := make([]domain.MockRouteLog, len(s.logs))
	for i, entry := range s.logs {
		logs[len(s.logs)-1-i] = entry
	}

	return domain.MockServerStatus{
		Running:    s.running,
		Port:       s.port,
		BaseURL:    s.baseURL,
		RouteCount: len(s.routes),
		Logs:       logs,
	}
}

// handler serves requests of one run (generation).
func (s *Server) handler(gen int, opts Options) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.RLock()
		routes := s.routes
		s.mu.RUnlock()

		path := r.URL.Path

		if opts.CORS {
			setCORSHeaders(w, r)
			if r.Method == http.MethodOptions && pathExists(routes, path) {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}

		route := findRoute(routes, r.Method, path)
		if route == nil {
			s.recordLog(gen, r.Method, path, http.StatusNotFound, "")
			writeNotFound(w)

			return
		}

		s.respond(gen, w, r, route)
	})
}

func setCORSHeaders(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS, HEAD")
	h.Set("Access-Control-Allow-Headers", "*")

	// Chrome's Private Network Access preflight must be answered explicitly.
	if r.Header.Get("Access-Control-Request-Private-Network") == "true" {
		h.Set("Access-Control-Allow-Private-Network", "true")
	}
}

func writeNotFound(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte(`{"error":"No matching TAPA mock route"}`))
}

// respond writes the route's saved example.
func (s *Server) respond(gen int, w http.ResponseWriter, r *http.Request, route *mockRoute) {
	applyExampleHeaders(w.Header(), route.headers)
	if w.Header().Get("Content-Type") == "" {
		w.Header().Set("Content-Type", "application/json")
	}

	status := exampleStatus(route.status)
	s.recordLog(gen, r.Method, r.URL.Path, status, route.exampleID)

	w.WriteHeader(status)
	_, _ = w.Write([]byte(route.body))
}

// exampleStatus defaults an unset status to 200 and maps statuses net/http cannot send as a final
// response (below 200 or above 599) to 500 instead of panicking the handler.
func exampleStatus(status int) int {
	switch {
	case status <= 0:
		return http.StatusOK
	case status < 200 || status > 599:
		return http.StatusInternalServerError
	}

	return status
}

// applyExampleHeaders copies the enabled example headers. A key listed several times (Set-Cookie,
// Link, Vary) keeps every value; hop-by-hop framing headers are left to net/http.
func applyExampleHeaders(dst http.Header, headers []domain.KeyValue) {
	seen := make(map[string]bool)

	for _, h := range headers {
		if !h.Enabled || h.Key == "" {
			continue
		}

		switch strings.ToLower(h.Key) {
		case "content-length", "content-encoding", "transfer-encoding":
			continue
		}

		canonical := http.CanonicalHeaderKey(h.Key)
		if !seen[canonical] {
			dst.Del(canonical)
			seen[canonical] = true
		}

		dst.Add(canonical, h.Value)
	}
}

// recordLog keeps the newest maxLogEntries entries. Entries from handlers of a previous run are dropped.
func (s *Server) recordLog(gen int, method, path string, status int, exampleID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if gen != s.generation {
		return
	}

	s.logs = append(s.logs, domain.MockRouteLog{
		ID:               uuid.NewString(),
		Method:           method,
		Path:             truncatePath(path),
		StatusCode:       status,
		MatchedExampleID: exampleID,
		Timestamp:        time.Now().UTC(),
	})

	if len(s.logs) > maxLogEntries {
		kept := make([]domain.MockRouteLog, maxLogEntries)
		copy(kept, s.logs[len(s.logs)-maxLogEntries:])
		s.logs = kept
	}
}

func truncatePath(path string) string {
	if len(path) <= maxLogPath {
		return path
	}

	cut := maxLogPath
	for cut > 0 && !utf8.RuneStart(path[cut]) {
		cut--
	}

	return path[:cut] + "..."
}
