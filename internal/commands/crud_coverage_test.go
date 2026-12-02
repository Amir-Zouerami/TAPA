package commands_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/commands"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func execCmdMap(t *testing.T, reg *commands.Registry, name string, args map[string]any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(args)
	require.NoError(t, err)
	out, err := reg.Execute(context.Background(), commands.CallContext{ClientName: "cov-test"}, name, raw)
	require.NoError(t, err, "command %s failed", name)
	b, err := json.Marshal(out)
	require.NoError(t, err)
	var m map[string]any
	if err := json.Unmarshal(b, &m); err == nil {
		return m
	}
	return map[string]any{"_raw": string(b)}
}

func TestCommands_CRUDCoverage(t *testing.T) {
	te := newTestEnv(t)
	setPolicy(t, te, domain.AgentSettings{
		Enabled:      true,
		AllowRead:    true,
		AllowEdit:    true,
		AllowExecute: true,
		AllowSecrets: false,
	})

	// Collections: create -> get -> update -> duplicate -> list -> delete
	createdCol := execCmdMap(t, te.reg, "collections_create", map[string]any{
		"name":        "Cov Col",
		"description": "initial",
	})
	colID := createdCol["id"].(string)
	assert.Equal(t, "Cov Col", createdCol["name"])

	gotCol := execCmdMap(t, te.reg, "collections_get", map[string]any{"id": colID})
	assert.NotNil(t, gotCol["collection"])

	updatedCol := execCmdMap(t, te.reg, "collections_update", map[string]any{
		"id":          colID,
		"name":        "Cov Col Renamed",
		"description": "updated",
	})
	assert.Equal(t, "Cov Col Renamed", updatedCol["name"])

	dupCol := execCmdMap(t, te.reg, "collections_duplicate", map[string]any{"id": colID})
	dupColID := dupCol["id"].(string)
	assert.NotEqual(t, colID, dupColID)

	// Folders: create -> list -> get -> update -> delete
	folder := execCmdMap(t, te.reg, "folders_create", map[string]any{
		"collectionId": colID,
		"name":         "Users",
	})
	folderID := folder["id"].(string)
	assert.Equal(t, "Users", folder["name"])

	_ = execCmdMap(t, te.reg, "folders_list", map[string]any{"collectionId": colID})
	gotFolder := execCmdMap(t, te.reg, "folders_get", map[string]any{"id": folderID})
	assert.Equal(t, folderID, gotFolder["id"])

	updFolder := execCmdMap(t, te.reg, "folders_update", map[string]any{"id": folderID, "name": "Accounts"})
	assert.Equal(t, "Accounts", updFolder["name"])

	// Requests: create -> get -> update (hits applyRequestPatch) -> duplicate -> list
	req := execCmdMap(t, te.reg, "requests_create", map[string]any{
		"collectionId": colID,
		"folderId":     folderID,
		"name":         "Get User",
		"method":       "GET",
		"url":          "https://example.com/user",
	})
	reqID := req["id"].(string)
	assert.Equal(t, "Get User", req["name"])

	gotReq := execCmdMap(t, te.reg, "requests_get", map[string]any{"id": reqID})
	assert.Equal(t, reqID, gotReq["id"])

	updReq := execCmdMap(t, te.reg, "requests_update", map[string]any{
		"id":         reqID,
		"name":       "Update User",
		"method":     "POST",
		"url":        "https://example.com/user/2",
		"body":       `{"a":1}`,
		"bodyFormat": "json",
		"preScript":  "Tapa.log('pre')",
		"testScript": "Tapa.log('test')",
	})
	assert.Equal(t, "Update User", updReq["name"])
	assert.Equal(t, "POST", updReq["method"])

	dupReq := execCmdMap(t, te.reg, "requests_duplicate", map[string]any{"id": reqID})
	dupReqID := dupReq["id"].(string)
	assert.NotEqual(t, reqID, dupReqID)

	// Examples: save -> list -> delete
	ex := execCmdMap(t, te.reg, "examples_save", map[string]any{
		"requestId":  reqID,
		"name":       "200 OK",
		"statusCode": 200,
		"body":       `{"ok":true}`,
	})
	exID := ex["id"].(string)
	assert.Equal(t, "200 OK", ex["name"])

	_ = execCmdMap(t, te.reg, "examples_list", map[string]any{"requestId": reqID})
	_ = execCmdMap(t, te.reg, "examples_delete", map[string]any{"id": exID})

	// Cleanup requests, folders, collections
	_ = execCmdMap(t, te.reg, "requests_delete", map[string]any{"id": dupReqID})
	_ = execCmdMap(t, te.reg, "requests_delete", map[string]any{"id": reqID})
	_ = execCmdMap(t, te.reg, "folders_delete", map[string]any{"id": folderID})
	_ = execCmdMap(t, te.reg, "collections_delete", map[string]any{"id": dupColID})
	_ = execCmdMap(t, te.reg, "collections_delete", map[string]any{"id": colID})

	// Import Postman collection
	_ = execCmdMap(t, te.reg, "import_collection", map[string]any{
		"format":  "postman",
		"content": `{"info":{"name":"Imported PM","schema":"https://schema.getpostman.com/json/collection/v2.1.0/collection.json"},"item":[{"name":"Ping","request":{"method":"GET","url":{"raw":"https://example.com/ping"}}}]}`,
	})

	// History: list & clear
	_ = execCmdMap(t, te.reg, "history_list", map[string]any{})
	_ = execCmdMap(t, te.reg, "history_clear", map[string]any{})
}
