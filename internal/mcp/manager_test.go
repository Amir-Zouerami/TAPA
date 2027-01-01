package mcp_test

import (
	"net"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/agents"
	"github.com/Amir-Zouerami/TAPA/internal/commands"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/mcp"
)

func TestHTTPManager_StartStopReconcile(t *testing.T) {
	srv := mcp.NewServer(commands.NewRegistry(nil), "mgr-test")
	mgr := mcp.NewHTTPManager(srv, agents.NewSessionTracker(nil))
	defer mgr.Close()

	// Off by default.
	require.NoError(t, mgr.Apply(domain.DefaultAgentSettings()))
	assert.Empty(t, mgr.Address())

	// Enabled without token stays off.
	require.NoError(t, mgr.Apply(domain.AgentSettings{Enabled: true, HTTPEnabled: true, HTTPPort: 0}))
	assert.Empty(t, mgr.Address())

	// Enabled with token starts on loopback.
	cfg := domain.AgentSettings{Enabled: true, HTTPEnabled: true, HTTPPort: 18799, HTTPToken: "test-bearer-123"}
	require.NoError(t, mgr.Apply(cfg))
	addr := mgr.Address()
	require.NotEmpty(t, addr)

	// Rejects missing bearer token.
	resp, err := http.Get("http://" + addr + "/mcp")
	require.NoError(t, err)
	_ = resp.Body.Close()
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	// Accepts matching bearer token.
	req, _ := http.NewRequest(http.MethodGet, "http://"+addr+"/mcp", nil)
	req.Header.Set("Authorization", "Bearer test-bearer-123")
	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	_ = resp.Body.Close()
	assert.NotEqual(t, http.StatusUnauthorized, resp.StatusCode)

	// Port conflict returns an error without crashing.
	conflict := domain.AgentSettings{Enabled: true, HTTPEnabled: true, HTTPPort: 18799, HTTPToken: "other-tok"}
	mgr2 := mcp.NewHTTPManager(srv, agents.NewSessionTracker(nil))
	defer mgr2.Close()
	assert.Error(t, mgr2.Apply(conflict))

	// Token rotation replaces the listener's accepted token.
	rotated := cfg
	rotated.HTTPToken = "rotated-bearer-456"
	require.NoError(t, mgr.Apply(rotated))
	addr2 := mgr.Address()
	require.NotEmpty(t, addr2)

	oldReq, _ := http.NewRequest(http.MethodGet, "http://"+addr2+"/mcp", nil)
	oldReq.Header.Set("Authorization", "Bearer test-bearer-123")
	oldResp, err := http.DefaultClient.Do(oldReq)
	require.NoError(t, err)
	_ = oldResp.Body.Close()
	assert.Equal(t, http.StatusUnauthorized, oldResp.StatusCode)

	newReq, _ := http.NewRequest(http.MethodGet, "http://"+addr2+"/mcp", nil)
	newReq.Header.Set("Authorization", "Bearer rotated-bearer-456")
	newResp, err := http.DefaultClient.Do(newReq)
	require.NoError(t, err)
	_ = newResp.Body.Close()
	assert.NotEqual(t, http.StatusUnauthorized, newResp.StatusCode)

	// Kill switch off stops the listener immediately.
	rotated.Enabled = false
	require.NoError(t, mgr.Apply(rotated))
	assert.Empty(t, mgr.Address())
}

func TestHTTPManager_StatusExplainsAPortClash(t *testing.T) {
	taken, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer func() { _ = taken.Close() }()

	port := taken.Addr().(*net.TCPAddr).Port

	mgr := mcp.NewHTTPManager(mcp.NewServer(commands.NewRegistry(nil), "status-test"), agents.NewSessionTracker(nil))
	defer mgr.Close()

	require.Error(t, mgr.Apply(domain.AgentSettings{Enabled: true, HTTPEnabled: true, HTTPPort: port, HTTPToken: "t"}))

	status := mgr.Status()
	assert.False(t, status.Running)
	assert.Contains(t, status.Error, "not available")

	// Off again: the old complaint goes away.
	require.NoError(t, mgr.Apply(domain.DefaultAgentSettings()))
	assert.Empty(t, mgr.Status().Error)

	// A free port works and reports where it listens.
	require.NoError(t, taken.Close())
	require.NoError(t, mgr.Apply(domain.AgentSettings{Enabled: true, HTTPEnabled: true, HTTPPort: port, HTTPToken: "t"}))

	status = mgr.Status()
	assert.True(t, status.Running)
	assert.Equal(t, taken.Addr().String(), status.Address)
	assert.Empty(t, status.Error)
}
