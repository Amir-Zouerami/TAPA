package mcp

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/agents"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// HTTPManager starts, reconfigures, and stops the optional loopback streamable-HTTP MCP server
// based on AgentSettings. It binds strictly to 127.0.0.1 and stays off unless enabled with a token.
type HTTPManager struct {
	opMu     sync.Mutex // serializes Apply/Close transitions without blocking Address() reads
	mu       sync.Mutex
	server   *Server
	sessions *agents.SessionTracker
	httpSrv  *http.Server
	addr     string
	port     int
	token    string
	lastErr  string
}

// NewHTTPManager constructs an idle manager backed by server.
func NewHTTPManager(server *Server, sessions *agents.SessionTracker) *HTTPManager {
	return &HTTPManager{
		server:   server,
		sessions: sessions,
	}
}

// Address returns the bound loopback host:port while running, or empty when stopped.
func (m *HTTPManager) Address() string {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.addr
}

// Status reports whether the server is running and, when it is not, why it could not start.
func (m *HTTPManager) Status() domain.AgentHTTPStatus {
	m.mu.Lock()
	defer m.mu.Unlock()

	return domain.AgentHTTPStatus{Running: m.addr != "", Address: m.addr, Error: m.lastErr}
}

func (m *HTTPManager) setLastError(msg string) {
	m.mu.Lock()
	m.lastErr = msg
	m.mu.Unlock()
}

// Apply reconciles the running loopback HTTP MCP server with settings.
func (m *HTTPManager) Apply(settings domain.AgentSettings) error {
	m.opMu.Lock()
	defer m.opMu.Unlock()

	token := strings.TrimSpace(settings.HTTPToken)
	if !settings.Enabled || !settings.HTTPEnabled || token == "" {
		m.mu.Lock()
		prev := m.detachLocked()
		m.mu.Unlock()
		shutdownServer(prev)
		m.setLastError("")

		return nil
	}

	port := settings.HTTPPort
	if port <= 0 {
		port = domain.DefaultAgentHTTPPort
	}

	m.mu.Lock()
	if m.httpSrv != nil && m.port == port && m.token == token {
		m.mu.Unlock()
		return nil
	}
	prev := m.detachLocked()
	m.mu.Unlock()

	shutdownServer(prev)

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		m.setLastError(fmt.Sprintf("Port %d is not available (another program may be using it). Pick a different port.", port))

		return fmt.Errorf("listen loopback HTTP MCP on port %d: %w", port, err)
	}

	srv := &http.Server{
		Handler:           m.server.NewStreamableHTTPHandler(token, m.sessions),
		ReadHeaderTimeout: 10 * time.Second,
	}

	m.mu.Lock()
	m.httpSrv = srv
	m.lastErr = ""
	m.addr = ln.Addr().String()
	m.port = port
	m.token = token
	m.mu.Unlock()

	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Printf("mcp http server stopped: %v", err)
		}
	}()

	return nil
}

// Close shuts down the HTTP MCP server if running.
func (m *HTTPManager) Close() {
	m.opMu.Lock()
	defer m.opMu.Unlock()

	m.mu.Lock()
	prev := m.detachLocked()
	m.mu.Unlock()

	shutdownServer(prev)
}

func (m *HTTPManager) detachLocked() *http.Server {
	srv := m.httpSrv
	m.httpSrv = nil
	m.addr = ""
	m.port = 0
	m.token = ""
	return srv
}

func shutdownServer(srv *http.Server) {
	if srv == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		_ = srv.Close()
	}
}
