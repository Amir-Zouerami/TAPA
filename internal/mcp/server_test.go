package mcp_test

import (
	"context"
	"path/filepath"
	"testing"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/commands"
	"github.com/Amir-Zouerami/TAPA/internal/mcp"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
	"github.com/Amir-Zouerami/TAPA/internal/services"
	"github.com/Amir-Zouerami/TAPA/internal/wiring"
)

type noopSecrets struct{}

func (noopSecrets) GetSecret(context.Context, string) (string, error) {
	return "", ports.ErrSecretNotFound
}
func (noopSecrets) SetSecret(context.Context, string, string) error { return nil }
func (noopSecrets) DeleteSecret(context.Context, string) error      { return nil }

func newConnectedPair(t *testing.T) (*sdkmcp.ClientSession, *commands.Registry, *services.Suite) {
	t.Helper()
	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "mcp.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })

	svc := services.NewSuite(store, store, store, noopSecrets{}, httpx.NewExecutor(), scripting.NewGojaRunner(), wiring.Adapters())
	t.Cleanup(func() { services.Shutdown(ctx, svc) })

	reg := commands.NewRegistry(svc, commands.WithAuditStore(store))
	srv := mcp.NewServer(reg, "sdk-test")

	serverTransport, clientTransport := sdkmcp.NewInMemoryTransports()
	serverSession, err := srv.SDK().Connect(ctx, serverTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = serverSession.Close() })

	client := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "test-client", Version: "1.0.0"}, nil)
	clientSession, err := client.Connect(ctx, clientTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = clientSession.Close() })

	return clientSession, reg, svc
}

func TestSDKProtocolFlows_ToolsResourcesPrompts(t *testing.T) {
	session, reg, _ := newConnectedPair(t)
	ctx := context.Background()

	// Ping works cleanly.
	require.NoError(t, session.Ping(ctx, nil))

	// Tools list matches registry count and includes annotations.
	toolRes, err := session.ListTools(ctx, nil)
	require.NoError(t, err)
	assert.Len(t, toolRes.Tools, len(reg.Commands()))
	for _, tool := range toolRes.Tools {
		assert.NotEmpty(t, tool.Description)
		assert.NotNil(t, tool.Annotations)
	}

	// Read tool succeeds.
	okRes, err := session.CallTool(ctx, &sdkmcp.CallToolParams{Name: "collections_list", Arguments: map[string]any{}})
	require.NoError(t, err)
	assert.False(t, okRes.IsError)

	// Denied write tool returns actionable isError.
	deniedRes, err := session.CallTool(ctx, &sdkmcp.CallToolParams{Name: "collections_create", Arguments: map[string]any{"name": "Nope"}})
	require.NoError(t, err)
	assert.True(t, deniedRes.IsError)
	require.NotEmpty(t, deniedRes.Content)

	// Resources list and read.
	resList, err := session.ListResources(ctx, nil)
	require.NoError(t, err)
	assert.Len(t, resList.Resources, 4)

	for _, uri := range []string{"tapa://collections", "tapa://environments", "tapa://guide", "tapa://typings"} {
		got, err := session.ReadResource(ctx, &sdkmcp.ReadResourceParams{URI: uri})
		require.NoError(t, err, "resource %s", uri)
		require.NotEmpty(t, got.Contents)
	}

	// Prompts list and get.
	promptList, err := session.ListPrompts(ctx, nil)
	require.NoError(t, err)
	assert.Len(t, promptList.Prompts, 2)

	gotPrompt, err := session.GetPrompt(ctx, &sdkmcp.GetPromptParams{
		Name:      "write_tests_for_response",
		Arguments: map[string]string{"method": "GET", "url": "https://x.test", "responseBody": "{}"},
	})
	require.NoError(t, err)
	require.NotEmpty(t, gotPrompt.Messages)
}

func TestResources_RespectKillSwitch(t *testing.T) {
	session, _, svc := newConnectedPair(t)
	ctx := context.Background()

	cfg, err := svc.GetSettings(ctx)
	require.NoError(t, err)
	cfg.Agent.Enabled = false
	_, err = svc.SaveSettings(ctx, cfg)
	require.NoError(t, err)

	for _, uri := range []string{"tapa://collections", "tapa://environments", "tapa://guide", "tapa://typings"} {
		_, err := session.ReadResource(ctx, &sdkmcp.ReadResourceParams{URI: uri})
		assert.Error(t, err, "resource %s must be blocked when kill switch is off", uri)
	}
}
