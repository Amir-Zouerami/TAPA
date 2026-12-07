package mcp_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/Amir-Zouerami/TAPA/internal/agents"
	"github.com/Amir-Zouerami/TAPA/internal/commands"
	"github.com/Amir-Zouerami/TAPA/internal/mcp"
)

func TestHTTPHandler_EnforcesLoopbackHostAndBearerToken(t *testing.T) {
	reg := commands.NewRegistry(nil)
	srv := mcp.NewServer(reg, "http-test")
	sessions := agents.NewSessionTracker(nil)

	t.Run("fails closed when bearer token is empty", func(t *testing.T) {
		h := srv.NewStreamableHTTPHandler("", sessions)
		req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:18741/mcp", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("rejects non-loopback Host header", func(t *testing.T) {
		h := srv.NewStreamableHTTPHandler("secret-tok", sessions)
		req := httptest.NewRequest(http.MethodPost, "http://evil.example:18741/mcp", nil)
		req.Header.Set("Authorization", "Bearer secret-tok")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusForbidden, rec.Code)
	})

	t.Run("rejects wrong bearer token", func(t *testing.T) {
		h := srv.NewStreamableHTTPHandler("secret-tok", sessions)
		req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:18741/mcp", nil)
		req.Header.Set("Authorization", "Bearer wrong")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("accepts loopback host with matching bearer token", func(t *testing.T) {
		h := srv.NewStreamableHTTPHandler("secret-tok", sessions)
		req := httptest.NewRequest(http.MethodGet, "http://localhost:18741/mcp", nil)
		req.Header.Set("Authorization", "Bearer secret-tok")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		// Official SDK streamable handler answers past our auth middleware (not 401/403).
		assert.NotEqual(t, http.StatusUnauthorized, rec.Code)
		assert.NotEqual(t, http.StatusForbidden, rec.Code)
	})
}
