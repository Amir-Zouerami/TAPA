package commands_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

func editEnv(t *testing.T) *testEnv {
	t.Helper()

	te := newTestEnv(t)
	setPolicy(t, te, domain.AgentSettings{Enabled: true, AllowRead: true, AllowEdit: true})

	return te
}

func storedRequest(t *testing.T, te *testEnv, id string) domain.Request {
	t.Helper()

	snap, err := te.svc.GetWorkspaceSnapshot(context.Background())
	require.NoError(t, err)

	for _, r := range snap.Requests {
		if r.ID == id {
			return r
		}
	}

	t.Fatalf("request %q was not saved", id)

	return domain.Request{}
}

func TestAgentEdit_PlainKeyValuePairsAreEnabledAndGetIDs(t *testing.T) {
	te := editEnv(t)

	col := execCmdMap(t, te.reg, "collections_create", map[string]any{"name": "Kv"})
	req := execCmdMap(t, te.reg, "requests_create", map[string]any{
		"collectionId": col["id"],
		"name":         "List",
		"method":       "GET",
		"url":          "https://example.com/items",
		"headers":      []map[string]any{{"key": "X-Trace", "value": "on"}},
		"queryParams":  []map[string]any{{"key": "page", "value": "2"}, {"key": "debug", "value": "1", "enabled": false}},
	})

	saved := storedRequest(t, te, req["id"].(string))
	require.Len(t, saved.Headers, 1)
	assert.True(t, saved.Headers[0].Enabled, "a header sent without \"enabled\" is used")
	assert.NotEmpty(t, saved.Headers[0].ID)
	require.Len(t, saved.QueryParams, 2)
	assert.True(t, saved.QueryParams[0].Enabled)
	assert.False(t, saved.QueryParams[1].Enabled, "an explicit false is kept")
}

func TestAgentEdit_RequestUpdateReplacesListsAndKeepsStoredCredentials(t *testing.T) {
	te := editEnv(t)

	col := execCmdMap(t, te.reg, "collections_create", map[string]any{"name": "Auth"})
	req := execCmdMap(t, te.reg, "requests_create", map[string]any{
		"collectionId": col["id"],
		"name":         "Me",
		"method":       "GET",
		"url":          "https://example.com/me",
		"auth":         map[string]any{"type": "bearer", "bearerToken": "tok-123"},
		"headers":      []map[string]any{{"key": "X-Old", "value": "1"}},
	})
	id := req["id"].(string)

	// What an agent gets back when it reads the request: the credential is masked.
	read := execCmdMap(t, te.reg, "requests_get", map[string]any{"id": id})
	auth := read["auth"].(map[string]any)
	require.Equal(t, redact.Placeholder, auth["bearerToken"])

	execCmdMap(t, te.reg, "requests_update", map[string]any{
		"id":              id,
		"description":     "Current user",
		"auth":            auth, // sent back unchanged
		"headers":         []map[string]any{{"key": "X-New", "value": "2"}},
		"timeoutMs":       5000,
		"followRedirects": false,
	})

	saved := storedRequest(t, te, id)
	assert.Equal(t, "Current user", saved.Description)
	assert.Equal(t, 5000, saved.TimeoutMs)
	assert.False(t, saved.FollowRedirects)
	require.Len(t, saved.Headers, 1)
	assert.Equal(t, "X-New", saved.Headers[0].Key, "the header list is replaced")
	assert.Contains(t, storedSecrets(te), "tok-123", "the stored token survives a masked round trip")
	assert.NotContains(t, storedSecrets(te), redact.Placeholder)

	// A changed credential does replace it.
	execCmdMap(t, te.reg, "requests_update", map[string]any{
		"id":   id,
		"auth": map[string]any{"type": "bearer", "bearerToken": "tok-456"},
	})

	assert.Contains(t, storedSecrets(te), "tok-456")
}

func storedSecrets(te *testEnv) []string {
	out := make([]string, 0, len(te.secrets.data))
	for _, v := range te.secrets.data {
		out = append(out, v)
	}

	return out
}

func TestAgentEdit_CollectionsAndFoldersTakeVariablesHeadersAndAuth(t *testing.T) {
	te := editEnv(t)

	col := execCmdMap(t, te.reg, "collections_create", map[string]any{"name": "Shared"})
	colID := col["id"].(string)

	updated := execCmdMap(t, te.reg, "collections_update", map[string]any{
		"id":            colID,
		"variables":     []map[string]any{{"key": "baseUrl", "value": "https://api.example.com"}},
		"sharedHeaders": []map[string]any{{"key": "X-Team", "value": "core"}},
		"sharedAuth":    map[string]any{"type": "bearer", "bearerToken": "shared-tok"},
	})

	vars := updated["variables"].([]any)
	require.Len(t, vars, 1)
	assert.Equal(t, "baseUrl", vars[0].(map[string]any)["key"])
	assert.Equal(t, true, vars[0].(map[string]any)["enabled"])
	assert.Len(t, updated["sharedHeaders"].([]any), 1)
	assert.Equal(t, redact.Placeholder, updated["sharedAuth"].(map[string]any)["bearerToken"], "the reply never shows the credential")

	folder := execCmdMap(t, te.reg, "folders_create", map[string]any{"collectionId": colID, "name": "Admin"})
	folderUpdated := execCmdMap(t, te.reg, "folders_update", map[string]any{
		"id":            folder["id"],
		"description":   "Admin endpoints",
		"sharedHeaders": []map[string]any{{"key": "X-Admin", "value": "1"}},
	})
	assert.Equal(t, "Admin endpoints", folderUpdated["description"])
	assert.Len(t, folderUpdated["sharedHeaders"].([]any), 1)
}

func TestAgentEdit_ExamplesKeepTheirHeadersAndContentType(t *testing.T) {
	te := editEnv(t)

	col := execCmdMap(t, te.reg, "collections_create", map[string]any{"name": "Ex"})
	req := execCmdMap(t, te.reg, "requests_create", map[string]any{
		"collectionId": col["id"], "name": "One", "method": "GET", "url": "https://example.com/1",
	})

	ex := execCmdMap(t, te.reg, "examples_save", map[string]any{
		"requestId":   req["id"],
		"name":        "200 OK",
		"statusCode":  200,
		"statusText":  "OK",
		"contentType": "application/json",
		"headers":     []map[string]any{{"key": "Content-Type", "value": "application/json"}},
		"body":        `{"ok":true}`,
	})

	assert.Equal(t, "OK", ex["statusText"])
	assert.Equal(t, "application/json", ex["contentType"])
	assert.Len(t, ex["headers"].([]any), 1)
}

func TestAgentEdit_ASecretHeaderSurvivesBeingResentMaskedWithOrWithoutItsID(t *testing.T) {
	te := editEnv(t)

	col := execCmdMap(t, te.reg, "collections_create", map[string]any{"name": "Hdr"})
	req := execCmdMap(t, te.reg, "requests_create", map[string]any{
		"collectionId": col["id"], "name": "H", "method": "GET", "url": "https://example.com/h",
		"headers": []map[string]any{
			{"key": "X-Api-Key", "value": "key-777", "isSecret": true},
			{"key": "X-Plain", "value": "a"},
		},
	})
	id := req["id"].(string)
	before := storedRequest(t, te, id)
	require.Len(t, before.Headers, 2)
	secretID := before.Headers[0].ID
	require.NotEmpty(t, secretID)

	// Without the id: the masked value and the key are enough to keep the secret.
	execCmdMap(t, te.reg, "requests_update", map[string]any{
		"id": id,
		"headers": []map[string]any{
			{"key": "X-Api-Key", "value": redact.Placeholder, "isSecret": true},
			{"key": "X-Plain", "value": "b"},
		},
	})

	after := storedRequest(t, te, id)
	require.Len(t, after.Headers, 2)
	assert.Equal(t, secretID, after.Headers[0].ID, "the same item keeps its id, so its keychain entry is still found")
	assert.Equal(t, before.Headers[1].ID, after.Headers[1].ID)
	assert.Contains(t, storedSecrets(te), "key-777")
	assert.NotContains(t, storedSecrets(te), redact.Placeholder)
	assert.Equal(t, "b", after.Headers[1].Value)
}

func TestAgentEdit_EnvironmentVariablesKeepSecretsWhenResentMasked(t *testing.T) {
	te := editEnv(t)

	env := execCmdMap(t, te.reg, "environments_create", map[string]any{
		"name":      "Stage",
		"variables": []map[string]any{{"key": "password", "value": "pw-1", "isSecret": true}, {"key": "host", "value": "h1"}},
	})
	id := env["id"].(string)

	execCmdMap(t, te.reg, "environments_update", map[string]any{
		"id": id,
		"variables": []map[string]any{
			{"key": "password", "value": redact.Placeholder, "isSecret": true},
			{"key": "host", "value": "h2"},
		},
	})

	assert.Contains(t, storedSecrets(te), "pw-1")
	assert.NotContains(t, storedSecrets(te), redact.Placeholder)
}
