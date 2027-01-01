package commands_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx/sensitive"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlstore"
	"github.com/Amir-Zouerami/TAPA/internal/commands"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
	"github.com/Amir-Zouerami/TAPA/internal/services"
	"github.com/Amir-Zouerami/TAPA/internal/wiring"
)

type memSecrets struct{ data map[string]string }

func newMemSecrets() *memSecrets { return &memSecrets{data: map[string]string{}} }
func (m *memSecrets) GetSecret(_ context.Context, k string) (string, error) {
	v, ok := m.data[k]
	if !ok {
		return "", ports.ErrSecretNotFound
	}
	return v, nil
}
func (m *memSecrets) SetSecret(_ context.Context, k, v string) error { m.data[k] = v; return nil }
func (m *memSecrets) DeleteSecret(_ context.Context, k string) error { delete(m.data, k); return nil }

type testEnv struct {
	svc     *services.Suite
	store   *sqlstore.Store
	reg     *commands.Registry
	secrets *memSecrets
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "test.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })

	secrets := newMemSecrets()
	svc := services.NewSuite(store, store, store, secrets, httpx.NewExecutor(), scripting.NewGojaRunner(), wiring.Adapters())
	t.Cleanup(func() { services.Shutdown(ctx, svc) })

	reg := commands.NewRegistry(svc, commands.WithAuditStore(store))
	return &testEnv{svc: svc, store: store, reg: reg, secrets: secrets}
}

func setPolicy(t *testing.T, te *testEnv, p domain.AgentSettings) {
	t.Helper()
	cfg, err := te.svc.GetSettings(context.Background())
	require.NoError(t, err)
	cfg.Agent = p
	_, err = te.svc.SaveSettings(context.Background(), cfg)
	require.NoError(t, err)
}

func TestPermissionMatrix_AllScopesAgainstAllCommands(t *testing.T) {
	te := newTestEnv(t)
	ctx := context.Background()
	scopes := []domain.AgentScope{
		domain.AgentScopeRead,
		domain.AgentScopeEdit,
		domain.AgentScopeExecute,
		domain.AgentScopeSecrets,
	}

	for _, active := range scopes {
		policy := domain.AgentSettings{
			Enabled:      true,
			AllowRead:    active == domain.AgentScopeRead,
			AllowEdit:    active == domain.AgentScopeEdit,
			AllowExecute: active == domain.AgentScopeExecute,
			AllowSecrets: active == domain.AgentScopeSecrets,
		}
		setPolicy(t, te, policy)

		for _, cmd := range te.reg.Commands() {
			_, err := te.reg.Execute(ctx, commands.CallContext{ClientName: "matrix-tester"}, cmd.Name, json.RawMessage("{}"))
			if cmd.Scope == active {
				// Allowed by policy; may still return UsageError for missing required args, never PolicyError.
				var policyErr *commands.PolicyError
				assert.NotErrorAs(t, err, &policyErr, "scope %s should allow %s", active, cmd.Name)
			} else {
				var policyErr *commands.PolicyError
				assert.ErrorAs(t, err, &policyErr, "scope %s should deny %s", active, cmd.Name)
				assert.Equal(t, commands.ExitPolicy, commands.ExitCode(err))
			}
		}
	}
}

func TestKillSwitch_AppliesLiveAndWritesAudit(t *testing.T) {
	te := newTestEnv(t)
	ctx := context.Background()

	// Default is enabled + read-only.
	_, err := te.reg.Execute(ctx, commands.CallContext{ClientName: "agent-a"}, "collections_list", json.RawMessage("{}"))
	require.NoError(t, err)

	// Flip kill switch off live.
	p := domain.DefaultAgentSettings()
	p.Enabled = false
	setPolicy(t, te, p)

	_, err = te.reg.Execute(ctx, commands.CallContext{ClientName: "agent-a"}, "collections_list", json.RawMessage("{}"))
	require.Error(t, err)
	assert.Equal(t, commands.ExitPolicy, commands.ExitCode(err))
	assert.Contains(t, err.Error(), "kill switch")

	entries, err := te.svc.ListAgentAudit(ctx, 10)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(entries), 2)
	assert.Equal(t, domain.AgentOutcomeDenied, entries[0].Outcome)
	assert.Equal(t, "agent-a", entries[0].ClientName)
	assert.Equal(t, domain.AgentOutcomeOK, entries[1].Outcome)
}

func TestRegistryEndToEnd_ScrubsSecretsAndUpdatesSafeSettingsOnly(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Authorization", "Bearer server-secret-header")
		_, _ = w.Write([]byte(`{"access_token":"secret-body-token-xyz","hello":"world"}`))
	}))
	defer srv.Close()

	te := newTestEnv(t)
	ctx := context.Background()

	setPolicy(t, te, domain.AgentSettings{
		Enabled:      true,
		AllowRead:    true,
		AllowEdit:    true,
		AllowExecute: true,
		AllowSecrets: false,
	})

	// Create collection -> folder -> request -> execute -> verify scrubbing.
	colRaw, err := te.reg.Execute(ctx, commands.CallContext{ClientName: "e2e"}, "collections_create", json.RawMessage(`{"name":"Agent Col"}`))
	require.NoError(t, err)
	col := colRaw.(domain.Collection)

	reqRaw, err := te.reg.Execute(ctx, commands.CallContext{ClientName: "e2e"}, "requests_create",
		json.RawMessage(`{"collectionId":"`+col.ID+`","name":"Get Secret","method":"GET","url":"`+srv.URL+`"}`))
	require.NoError(t, err)
	req := reqRaw.(domain.Request)

	execRaw, err := te.reg.Execute(ctx, commands.CallContext{ClientName: "e2e"}, "requests_execute",
		json.RawMessage(`{"requestId":"`+req.ID+`"}`))
	require.NoError(t, err)
	execJSON, _ := json.Marshal(execRaw)
	assert.NotContains(t, string(execJSON), "secret-body-token-xyz")
	assert.NotContains(t, string(execJSON), "server-secret-header")
	assert.Contains(t, string(execJSON), sensitive.Redacted)
	assert.Contains(t, string(execJSON), "world")

	// Environment secret is masked in read/export when allowSecrets is false.
	envRaw, err := te.reg.Execute(ctx, commands.CallContext{ClientName: "e2e"}, "environments_create",
		json.RawMessage(`{"name":"Staging","variables":[{"id":"v1","key":"token","value":"env-secret-abc","enabled":true,"isSecret":true}]}`))
	require.NoError(t, err)
	envJSON, _ := json.Marshal(envRaw)
	assert.NotContains(t, string(envJSON), "env-secret-abc")

	_, err = te.reg.Execute(ctx, commands.CallContext{ClientName: "e2e"}, "environments_export",
		json.RawMessage(`{"environmentId":"Staging","includeSecrets":true}`))
	require.Error(t, err)
	assert.Equal(t, commands.ExitPolicy, commands.ExitCode(err))

	// Safe settings update rejects attempts to pass privileged fields like "agent".
	_, err = te.reg.Execute(ctx, commands.CallContext{ClientName: "e2e"}, "settings_update",
		json.RawMessage(`{"theme":"light","agent":{"allowSecrets":true}}`))
	require.Error(t, err)
	assert.Equal(t, commands.ExitUsage, commands.ExitCode(err))

	// Valid safe settings update succeeds without escalating agent policy.
	_, err = te.reg.Execute(ctx, commands.CallContext{ClientName: "e2e"}, "settings_update",
		json.RawMessage(`{"theme":"light"}`))
	require.NoError(t, err)
	cfg, err := te.svc.GetSettings(ctx)
	require.NoError(t, err)
	assert.Equal(t, domain.ThemeLight, cfg.Theme)
	assert.False(t, cfg.Agent.AllowSecrets, "agents must not be able to grant themselves secrets scope")

	// Read-only docs & typings.
	guideRaw, err := te.reg.Execute(ctx, commands.CallContext{ClientName: "e2e"}, "guide_get", nil)
	require.NoError(t, err)
	assert.NotNil(t, guideRaw)

	typingsRaw, err := te.reg.Execute(ctx, commands.CallContext{ClientName: "e2e"}, "typings_get", nil)
	require.NoError(t, err)
	assert.NotNil(t, typingsRaw)
}

func TestAuditSummary_NeverLeaksGenericValueField(t *testing.T) {
	te := newTestEnv(t)
	ctx := context.Background()

	setPolicy(t, te, domain.AgentSettings{Enabled: true, AllowRead: true, AllowEdit: true})
	_, err := te.reg.Execute(ctx, commands.CallContext{ClientName: "audit-check"}, "environments_create",
		json.RawMessage(`{"id":"env-a","name":"Dev"}`))
	require.NoError(t, err)

	_, err = te.reg.Execute(ctx, commands.CallContext{ClientName: "audit-check"}, "environments_set_variable",
		json.RawMessage(`{"environmentId":"env-a","key":"apiKey","value":"MUST-NOT-APPEAR-IN-AUDIT"}`))
	require.NoError(t, err)

	entries, err := te.svc.ListAgentAudit(ctx, 10)
	require.NoError(t, err)
	require.NotEmpty(t, entries)
	assert.NotContains(t, entries[0].Summary, "MUST-NOT-APPEAR-IN-AUDIT")
	assert.Contains(t, entries[0].Summary, "varName=apiKey")
}

func TestEnvironmentsUpdate_PreservesUnflaggedSensitiveValueOnRedactedMarker(t *testing.T) {
	te := newTestEnv(t)
	ctx := context.Background()

	_, err := te.svc.SaveEnvironment(ctx, domain.Environment{
		ID:   "env-mix",
		Name: "Mix",
		Variables: []domain.KeyValue{
			{ID: "v1", Key: "api_key", Value: "real-unflagged-secret", Enabled: true, IsSecret: false},
		},
	})
	require.NoError(t, err)

	setPolicy(t, te, domain.AgentSettings{Enabled: true, AllowRead: true, AllowEdit: true})
	_, err = te.reg.Execute(ctx, commands.CallContext{ClientName: "upd"}, "environments_update",
		json.RawMessage(`{"id":"env-mix","variables":[{"id":"v1","key":"api_key","value":"`+sensitive.Redacted+`","enabled":true,"isSecret":false}]}`))
	require.NoError(t, err)

	snap, err := te.svc.GetWorkspaceSnapshot(ctx)
	require.NoError(t, err)
	var got string
	for _, e := range snap.Environments {
		if e.ID == "env-mix" {
			got = e.Variables[0].Value
		}
	}
	assert.Equal(t, "real-unflagged-secret", got)
}

func TestExecute_RemovesStoredSecretValuesFromAnyKeyAndRunReportURLs(t *testing.T) {
	const secret = "sk_live_Zx9Qp47LmNo2"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"message":"key ` + secret + ` accepted"}`))
	}))
	defer srv.Close()

	te := newTestEnv(t)
	ctx := context.Background()
	call := commands.CallContext{ClientName: "leak"}

	setPolicy(t, te, domain.AgentSettings{
		Enabled: true, AllowRead: true, AllowEdit: true, AllowExecute: true,
	})

	_, err := te.reg.Execute(ctx, call, "environments_create",
		json.RawMessage(`{"name":"Staging","variables":[{"id":"v1","key":"vendor","value":"`+secret+`","enabled":true,"isSecret":true}]}`))
	require.NoError(t, err)

	colRaw, err := te.reg.Execute(ctx, call, "collections_create", json.RawMessage(`{"name":"C"}`))
	require.NoError(t, err)
	col := colRaw.(domain.Collection)

	_, err = te.reg.Execute(ctx, call, "requests_create",
		json.RawMessage(`{"collectionId":"`+col.ID+`","name":"R","method":"GET","url":"`+srv.URL+`/p?api_key=queryvalue123"}`))
	require.NoError(t, err)

	report, err := te.reg.Execute(ctx, call, "collections_run",
		json.RawMessage(`{"collectionId":"`+col.ID+`","environmentId":"Staging"}`))
	require.NoError(t, err)

	out, _ := json.Marshal(report)
	assert.NotContains(t, string(out), "queryvalue123", "run report URLs must not carry query secrets")

	resp, err := te.reg.Execute(ctx, call, "requests_send",
		json.RawMessage(`{"method":"GET","url":"`+srv.URL+`","environmentId":"Staging"}`))
	require.NoError(t, err)

	out, _ = json.Marshal(resp)
	assert.NotContains(t, string(out), secret, "a stored secret must be removed wherever it appears")
	assert.Contains(t, string(out), "accepted")
}

func TestContentCommands_ReturnTheRealGuideAndTypings(t *testing.T) {
	te := newTestEnv(t)
	call := commands.CallContext{ClientName: "docs"}

	guide, err := te.reg.Execute(context.Background(), call, "guide_get", nil)
	require.NoError(t, err)
	g, _ := json.Marshal(guide)
	assert.Contains(t, string(g), "Tapa.test")

	typings, err := te.reg.Execute(context.Background(), call, "typings_get", nil)
	require.NoError(t, err)
	ty, _ := json.Marshal(typings)
	assert.Contains(t, string(ty), "declare const Tapa")
}
