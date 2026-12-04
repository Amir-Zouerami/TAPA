package services

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/events"
)

func TestCoverageBoost_EnvsToolsImportsAndHost(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "svc-cov.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })

	secrets := memSecrets{}
	exec := httpx.NewExecutor()
	svc := NewSuite(store, store, store, secrets, exec, scripting.NewGojaRunner().WithExecutor(exec), testAdapters())
	t.Cleanup(func() { Shutdown(ctx, svc) })

	bus := events.NewBus()
	AttachEventBus(svc, bus)
	AttachSessionLister(svc, nil)
	assert.Empty(t, ResolveAgentHTTPToken(ctx, svc))
	assert.NotNil(t, svc.currentPorts())
	assert.NotNil(t, svc.sec(ctx))

	// Environment: ImportDotEnv -> RevealEnvironmentSecret -> ExportDotEnv -> DeleteEnvironment
	env, err := svc.ImportDotEnv(ctx, "env-cov", "Cov Env", "BASE_URL=https://example.com\nAPI_KEY=secret-abc\n")
	require.NoError(t, err)
	assert.Equal(t, "Cov Env", env.Name)

	// Mark API_KEY as secret, save, reveal, export redacted and with secrets.
	for i := range env.Variables {
		if env.Variables[i].Key == "API_KEY" {
			env.Variables[i].IsSecret = true
		}
	}
	env, err = svc.SaveEnvironment(ctx, env)
	require.NoError(t, err)

	revealed, err := svc.RevealEnvironmentSecret(ctx, env.ID, "API_KEY")
	require.NoError(t, err)
	assert.Equal(t, "secret-abc", revealed)

	redactedDotEnv, err := svc.ExportDotEnv(ctx, env.ID, false)
	require.NoError(t, err)
	assert.NotContains(t, redactedDotEnv, "secret-abc")

	plainDotEnv, err := svc.ExportDotEnv(ctx, env.ID, true)
	require.NoError(t, err)
	assert.Contains(t, plainDotEnv, "secret-abc")

	require.NoError(t, svc.DeleteEnvironment(ctx, env.ID))

	// Execution tooling: PrettyFormatJSON, FilterResponseJSON, GenerateCode, InspectTemplateVariables, CancelExecution
	pretty, err := svc.PrettyFormatJSON(`{"a":1,"b":[2,3]}`)
	require.NoError(t, err)
	assert.Contains(t, pretty, "\n")

	filtered, err := svc.FilterResponseJSON(`{"items":[{"name":"one"},{"name":"two"}]}`, `.items[0].name`)
	require.NoError(t, err)
	assert.Contains(t, filtered, "one")

	code, err := svc.GenerateCode(ctx, "curl", domain.Request{
		Method: domain.MethodGET, URL: "https://example.com/ping",
	}, "")
	require.NoError(t, err)
	assert.Contains(t, code, "curl")

	vars, err := svc.InspectTemplateVariables(ctx, "{{missing_var}}", "", "")
	require.NoError(t, err)
	assert.NotEmpty(t, vars)

	assert.False(t, svc.CancelExecution("nonexistent-id"))

	// Host: ParseDeepLink
	dl, err := svc.ParseDeepLink("tapa://request/req-1")
	require.NoError(t, err)
	assert.Equal(t, "request", dl.Kind)

	// Imports: cURL, OpenAPI, Postman, HAR, Insomnia, WSDL
	req, err := svc.ImportCURL(`curl -X GET https://example.com/hello`)
	require.NoError(t, err)
	assert.Equal(t, domain.MethodGET, req.Method)

	pmCol, err := svc.ImportPostmanV21(ctx, `{"info":{"name":"PM Cov","schema":"https://schema.getpostman.com/json/collection/v2.1.0/collection.json"},"item":[{"name":"Ping","request":{"method":"GET","url":{"raw":"https://example.com/ping"}}}]}`)
	require.NoError(t, err)

	_, err = svc.ImportOpenAPIFile(ctx, `{"openapi":"3.0.0","info":{"title":"OA Cov","version":"1.0"},"paths":{"/ping":{"get":{"responses":{"200":{"description":"ok"}}}}}}`, "oa.json")
	require.NoError(t, err)

	_, err = svc.ImportHARFile(ctx, `{"log":{"entries":[{"request":{"method":"GET","url":"https://example.com/har","headers":[]}}]}}`)
	require.NoError(t, err)

	_, err = svc.ImportInsomniaV4(ctx, `{"_type":"export","__export_format":4,"resources":[{"_id":"wrk_1","_type":"workspace","name":"Ins Cov"},{"_id":"req_1","_type":"request","parentId":"wrk_1","name":"R1","method":"GET","url":"https://example.com/ins"}]}`)
	require.NoError(t, err)

	_, err = svc.ImportWSDLFile(ctx, `<definitions xmlns="http://schemas.xmlsoap.org/wsdl/" name="Svc"><service name="Svc"/></definitions>`, "svc.wsdl")
	require.ErrorContains(t, err, "SOAP")
	_ = svc.GetImportWarnings()

	// Exports + archive round-trip
	_, err = svc.ExportCollectionPostman(ctx, pmCol.ID)
	require.NoError(t, err)
	_, err = svc.ExportCollectionOpenAPI(ctx, pmCol.ID)
	require.NoError(t, err)
	_, err = svc.ExportCollectionOpenAPIYAML(ctx, pmCol.ID)
	require.NoError(t, err)
	archive, err := svc.ExportTapaArchive(ctx)
	require.NoError(t, err)
	assert.NotEmpty(t, archive)
	_, err = svc.ImportTapaArchive(ctx, archive)
	require.NoError(t, err)
	_, err = svc.ExportDatabaseBackup(ctx)
	require.NoError(t, err)

	// Workspace data: folders, requests, examples, history, audit/sessions, cookies
	folder, err := svc.SaveFolder(ctx, domain.Folder{ID: "f-cov", CollectionID: pmCol.ID, Name: "Folder Cov"})
	require.NoError(t, err)
	savedReq, err := svc.SaveRequest(ctx, domain.Request{ID: "r-cov", CollectionID: pmCol.ID, FolderID: folder.ID, Name: "Req Cov", Method: domain.MethodGET, URL: "https://example.com/cov"})
	require.NoError(t, err)
	ex, err := svc.SaveExample(ctx, domain.RequestExample{ID: "ex-cov", RequestID: savedReq.ID, Name: "OK", StatusCode: 200, Body: "{}"})
	require.NoError(t, err)
	require.NoError(t, svc.DeleteExample(ctx, ex.ID))
	require.NoError(t, svc.DeleteRequest(ctx, savedReq.ID))
	require.NoError(t, svc.DeleteFolder(ctx, folder.ID))

	// History & agent views
	hist, err := svc.ListHistory(ctx)
	require.NoError(t, err)
	_ = hist
	_, err = svc.ListAgentAudit(ctx, 10)
	require.NoError(t, err)
	assert.Empty(t, svc.ListAgentSessions())
	require.NoError(t, svc.ClearHistory(ctx))

	// Secret storage status & cookies
	status := svc.GetSecretStorageStatus()
	_ = status
	_ = svc.ListWorkspaceCookies()
	svc.DeleteWorkspaceCookie("example.com", "/", "sid")
	svc.ClearWorkspaceCookies()

	// Mock server & capture proxy lifecycle
	mockSt, err := svc.StartMockServer(ctx, 0)
	require.NoError(t, err)
	assert.True(t, mockSt.Running)
	assert.True(t, svc.GetMockServerStatus().Running)
	mockSt, err = svc.StopMockServer(ctx)
	require.NoError(t, err)
	assert.False(t, mockSt.Running)

	proxySt, err := svc.StartCaptureProxy(0)
	require.NoError(t, err)
	assert.True(t, proxySt.Running)
	assert.True(t, svc.GetCaptureProxyStatus().Running)
	_ = svc.ClearCaptureProxy()
	proxySt, err = svc.StopCaptureProxy(ctx)
	require.NoError(t, err)
	assert.False(t, proxySt.Running)

	// External secret cache & workspace snapshot
	svc.ClearExternalSecretCache()
	_, err = svc.GetWorkspaceSnapshot(ctx)
	require.NoError(t, err)

	// Update / duplicate / delete collection
	dup, err := svc.DuplicateCollection(ctx, pmCol.ID)
	require.NoError(t, err)
	require.NoError(t, svc.DeleteCollection(ctx, dup.ID))
	require.NoError(t, svc.DeleteCollection(ctx, pmCol.ID))
}
