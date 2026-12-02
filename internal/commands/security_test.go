package commands_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/commands"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/services"
)

func TestSecurity_HTTPTokenNeverReturnedAndStoredInKeychain(t *testing.T) {
	te := newTestEnv(t)
	ctx := context.Background()

	const secretToken = "super-secret-mcp-bearer-token-987654"
	cfg, err := te.svc.GetSettings(ctx)
	require.NoError(t, err)
	cfg.Agent.HTTPEnabled = true
	cfg.Agent.HTTPPort = 18741
	cfg.Agent.HTTPToken = secretToken
	saved, err := te.svc.SaveSettings(ctx, cfg)
	require.NoError(t, err)

	// SQLite/returned settings hold only the keychain placeholder, never the plaintext token.
	assert.Equal(t, domain.KeychainPlaceholder, saved.Agent.HTTPToken)
	assert.Equal(t, secretToken, services.ResolveAgentHTTPToken(ctx, te.svc))

	// No read command may return the token.
	for _, cmd := range te.reg.Commands() {
		if cmd.Scope != domain.AgentScopeRead {
			continue
		}
		res, err := te.reg.Execute(ctx, commands.CallContext{ClientName: "sec"}, cmd.Name, json.RawMessage("{}"))
		if err != nil {
			continue
		}
		raw, _ := json.Marshal(res)
		assert.NotContains(t, string(raw), secretToken, "command %s leaked HTTP MCP bearer token", cmd.Name)
	}
}

func TestUnknownArgumentsAreRejected(t *testing.T) {
	te := newTestEnv(t)
	ctx := context.Background()

	_, err := te.reg.Execute(ctx, commands.CallContext{ClientName: "typo"}, "collections_list", json.RawMessage(`{"unknownField":true}`))
	require.Error(t, err)
	assert.Equal(t, commands.ExitUsage, commands.ExitCode(err))
}

func TestTrailingJSONContentIsRejected(t *testing.T) {
	te := newTestEnv(t)
	ctx := context.Background()

	_, err := te.reg.Execute(ctx, commands.CallContext{ClientName: "trailing"}, "collections_list", json.RawMessage(`{}{"extra":1}`))
	require.Error(t, err)
	assert.Equal(t, commands.ExitUsage, commands.ExitCode(err))
}

func TestExecuteCommandsAreMarkedDestructive(t *testing.T) {
	te := newTestEnv(t)
	for _, name := range []string{"requests_send", "requests_execute", "collections_run"} {
		cmd, ok := te.reg.Lookup(name)
		require.True(t, ok, "missing command %s", name)
		assert.True(t, cmd.Destructive, "%s must be explicitly marked destructive", name)
		assert.False(t, cmd.ReadOnly, "%s must not be marked read-only", name)
	}
}
