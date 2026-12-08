package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/commands"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/services"
	"github.com/Amir-Zouerami/TAPA/internal/wiring"
)

func TestCLIHelpers_AndEndToEndCommands(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "cli.sqlite"))
	require.NoError(t, err)
	defer func() { _ = store.Close() }()

	svc := services.NewSuite(store, store, store, stubSecrets{}, httpx.NewExecutor(), scripting.NewGojaRunner(), wiring.Adapters())
	defer services.Shutdown(ctx, svc)

	reg := commands.NewRegistry(svc, commands.WithAuditStore(store))

	// headerFlags & iterationPrefix
	var hf headerFlags
	require.NoError(t, hf.Set("A: 1"))
	require.NoError(t, hf.Set("B: 2"))
	assert.Equal(t, "A: 1, B: 2", hf.String())
	assert.Equal(t, "", iterationPrefix(0))
	assert.Equal(t, "#2 ", iterationPrefix(2))

	// resolveEnvID
	_, err = svc.SaveEnvironment(ctx, domain.Environment{ID: "env-stage", Name: "Staging"})
	require.NoError(t, err)
	assert.Equal(t, "env-stage", resolveEnvID(ctx, svc, "staging"))
	assert.Equal(t, "env-stage", resolveEnvID(ctx, svc, "env-stage"))
	assert.Equal(t, "", resolveEnvID(ctx, svc, "  "))

	// printUsage & writeRegistryOutput & collections cmd
	printUsage(reg)
	assert.Equal(t, commands.ExitOK, writeRegistryOutput(map[string]any{"ok": true}, true))
	assert.Equal(t, commands.ExitOK, writeRegistryOutput(map[string]any{"ok": true}, false))
	assert.Equal(t, commands.ExitOK, runCollectionsCmd(ctx, svc, []string{"--json"}))
	assert.Equal(t, commands.ExitOK, runCollectionsCmd(ctx, svc, nil))

	// send cmd against local httptest server
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	assert.Equal(t, commands.ExitUsage, runSendCmd(ctx, svc, nil))
	assert.Equal(t, commands.ExitOK, runSendCmd(ctx, svc, []string{"GET", srv.URL, "-H", "X-Test: 1", "--json"}))

	// collection run + junit output
	col, err := svc.SaveCollection(ctx, domain.Collection{ID: "col-cli", Name: "CLI Col"})
	require.NoError(t, err)
	_, err = svc.SaveRequest(ctx, domain.Request{
		ID:           "req-cli",
		CollectionID: col.ID,
		Name:         "Ping",
		Method:       domain.MethodGET,
		URL:          srv.URL,
		TestScript:   `Tapa.test("200", () => Tapa.expect(Tapa.response.status).toBe(200));`,
	})
	require.NoError(t, err)

	junitPath := filepath.Join(t.TempDir(), "junit.xml")
	assert.Equal(t, commands.ExitOK, runCollectionCmd(ctx, svc, []string{col.Name, "--junit", junitPath}))
	data, err := os.ReadFile(junitPath)
	require.NoError(t, err)
	assert.Contains(t, string(data), "<testsuite")

	// registry CLI execution
	assert.Equal(t, commands.ExitOK, runRegistryCmd(ctx, reg, "collections_list", []string{"--json"}))
	assert.Equal(t, commands.ExitPolicy, runRegistryCmd(ctx, reg, "collections_create", []string{"--args", `{"name":"Denied"}`}))
}
