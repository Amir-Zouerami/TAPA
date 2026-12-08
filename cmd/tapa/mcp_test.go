package main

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

type stubSecrets struct{}

func (stubSecrets) GetSecret(context.Context, string) (string, error) {
	return "", ports.ErrSecretNotFound
}
func (stubSecrets) SetSecret(context.Context, string, string) error { return nil }
func (stubSecrets) DeleteSecret(context.Context, string) error      { return nil }

func TestCLIAndMCPParity_EveryRegistryCommandInBoth(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "parity.sqlite"))
	require.NoError(t, err)
	defer func() { _ = store.Close() }()

	svc := services.NewSuite(store, store, store, stubSecrets{}, httpx.NewExecutor(), scripting.NewGojaRunner(), wiring.Adapters())
	defer services.Shutdown(ctx, svc)

	reg := commands.NewRegistry(svc, commands.WithAuditStore(store))
	cliSet := make(map[string]bool)
	for _, name := range cliCommandNames(reg) {
		cliSet[name] = true
	}

	srv := mcp.NewServer(reg, "parity-check")
	serverTransport, clientTransport := sdkmcp.NewInMemoryTransports()
	serverSession, err := srv.SDK().Connect(ctx, serverTransport, nil)
	require.NoError(t, err)
	defer func() { _ = serverSession.Close() }()

	client := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "parity-client", Version: "1.0.0"}, nil)
	clientSession, err := client.Connect(ctx, clientTransport, nil)
	require.NoError(t, err)
	defer func() { _ = clientSession.Close() }()

	res, err := clientSession.ListTools(ctx, nil)
	require.NoError(t, err)

	mcpSet := make(map[string]bool, len(res.Tools))
	for _, tool := range res.Tools {
		mcpSet[tool.Name] = true
	}

	for _, cmd := range reg.Commands() {
		assert.True(t, cliSet[cmd.Name], "registry command %q missing from CLI", cmd.Name)
		assert.True(t, mcpSet[cmd.Name], "registry command %q missing from MCP tools/list", cmd.Name)
	}
	assert.Equal(t, len(cliSet), len(mcpSet))
}
