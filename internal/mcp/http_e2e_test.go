package mcp_test

import (
	"context"
	"net"
	"net/http"
	"path/filepath"
	"testing"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/agents"
	"github.com/Amir-Zouerami/TAPA/internal/commands"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/mcp"
	"github.com/Amir-Zouerami/TAPA/internal/services"
	"github.com/Amir-Zouerami/TAPA/internal/wiring"
)

// freePort asks the OS for a port nobody uses, so the test never clashes with a running TAPA.
func freePort(t *testing.T) int {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	defer func() { _ = ln.Close() }()

	return ln.Addr().(*net.TCPAddr).Port
}

type bearerTransport struct{ token string }

func (b bearerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+b.token)
	r.Header.Set("X-TAPA-Client", "e2e-client")

	return http.DefaultTransport.RoundTrip(r)
}

// A real MCP client connects to the loopback HTTP server the way Cursor or VS Code would, using
// the address, path and header the Settings snippets tell people to use.
func TestHTTPMCP_RealClientListsAndCallsTools(t *testing.T) {
	ctx := context.Background()

	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "e2e.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })

	svc := services.NewSuite(store, store, store, noopSecrets{}, httpx.NewExecutor(), scripting.NewGojaRunner(), wiring.Adapters())
	t.Cleanup(func() { services.Shutdown(ctx, svc) })

	cfg, err := svc.GetSettings(ctx)
	require.NoError(t, err)

	cfg.Agent = domain.AgentSettings{
		Enabled: true, AllowRead: true, AllowEdit: true,
		HTTPEnabled: true, HTTPPort: freePort(t), HTTPToken: "e2e-token",
	}
	_, err = svc.SaveSettings(ctx, cfg)
	require.NoError(t, err)

	reg := commands.NewRegistry(svc, commands.WithAuditStore(store))
	sessions := agents.NewSessionTracker(nil)
	mgr := mcp.NewHTTPManager(mcp.NewServer(reg, "http-mcp"), sessions)
	t.Cleanup(mgr.Close)

	require.NoError(t, mgr.Apply(cfg.Agent))
	require.NotEmpty(t, mgr.Address())

	client := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "e2e", Version: "1.0.0"}, nil)
	session, err := client.Connect(ctx, &sdkmcp.StreamableClientTransport{
		Endpoint:   "http://" + mgr.Address() + "/mcp",
		HTTPClient: &http.Client{Transport: bearerTransport{token: "e2e-token"}},
	}, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close() })

	assert.Equal(t, domain.Version, session.InitializeResult().ServerInfo.Version)

	tools, err := session.ListTools(ctx, nil)
	require.NoError(t, err)
	assert.Len(t, tools.Tools, len(reg.Commands()))

	created, err := session.CallTool(ctx, &sdkmcp.CallToolParams{
		Name:      "collections_create",
		Arguments: map[string]any{"name": "Made over HTTP"},
	})
	require.NoError(t, err)
	assert.False(t, created.IsError)

	listed, err := session.CallTool(ctx, &sdkmcp.CallToolParams{Name: "collections_list", Arguments: map[string]any{}})
	require.NoError(t, err)
	require.False(t, listed.IsError)
	require.NotEmpty(t, listed.Content)
	assert.Contains(t, listed.Content[0].(*sdkmcp.TextContent).Text, "Made over HTTP")
}
