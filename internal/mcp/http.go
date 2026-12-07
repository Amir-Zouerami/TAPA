package mcp

import (
	"context"
	"crypto/subtle"
	"net"
	"net/http"
	"strings"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Amir-Zouerami/TAPA/internal/agents"
)

// isLoopbackHost rejects non-loopback Host headers to protect against DNS rebinding.
func isLoopbackHost(hostport string) bool {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}

	host = strings.Trim(strings.ToLower(host), "[]")
	if host == "localhost" {
		return true
	}

	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// NewStreamableHTTPHandler returns a loopback-only HTTP handler speaking the official MCP
// streamable HTTP transport. Requests fail closed unless bearerToken is non-empty and matches.
func (s *Server) NewStreamableHTTPHandler(bearerToken string, sessions *agents.SessionTracker) http.Handler {
	mcpHandler := sdkmcp.NewStreamableHTTPHandler(func(_ *http.Request) *sdkmcp.Server {
		return s.inner
	}, &sdkmcp.StreamableHTTPOptions{
		Stateless: false,
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isLoopbackHost(r.Host) {
			http.Error(w, "forbidden: loopback host required", http.StatusForbidden)
			return
		}

		if strings.TrimSpace(bearerToken) == "" {
			http.Error(w, "unauthorized: HTTP MCP bearer token is not configured", http.StatusUnauthorized)
			return
		}

		auth := r.Header.Get("Authorization")
		got := strings.TrimPrefix(auth, "Bearer ")
		if !strings.HasPrefix(auth, "Bearer ") || subtle.ConstantTimeCompare([]byte(got), []byte(bearerToken)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		ctx, cancel := context.WithCancel(r.Context())
		defer cancel()

		if sessions != nil {
			client := sanitizeClientHeader(r.Header.Get("X-TAPA-Client"))
			id := sessions.Register(client, "http", cancel)
			sessions.Touch(id)
			defer sessions.Unregister(id)
		}

		mcpHandler.ServeHTTP(w, r.WithContext(ctx))
	})
}

func sanitizeClientHeader(raw string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(raw) {
		if r < 0x20 || r == 0x7f {
			continue
		}
		b.WriteRune(r)
		if b.Len() >= 64 {
			break
		}
	}

	return b.String()
}
