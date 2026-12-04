package services

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func duplicateFixture(t *testing.T) (*Suite, memSecrets) {
	t.Helper()

	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "d.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })

	secrets := memSecrets{}
	svc := NewSuite(store, store, store, secrets, httpx.NewExecutor(), nil, testAdapters())

	_, err = svc.SaveCollection(ctx, domain.Collection{
		ID: "c1", Name: "API",
		SchematicaProjectID: "proj", SyncMode: "pull",
		Variables:  []domain.KeyValue{{ID: "v1", Key: "token", Value: "COL-SECRET", IsSecret: true, Enabled: true}},
		SharedAuth: domain.AuthConfig{Type: domain.AuthBearer, BearerToken: "COL-BEARER"},
	})
	require.NoError(t, err)

	_, err = svc.SaveFolder(ctx, domain.Folder{
		ID: "f1", CollectionID: "c1", Name: "Users",
		SharedHeaders: []domain.KeyValue{{ID: "s1", Key: "X-Key", Value: "FOLDER-SECRET", IsSecret: true, Enabled: true}},
	})
	require.NoError(t, err)

	_, err = svc.SaveFolder(ctx, domain.Folder{ID: "f2", CollectionID: "c1", ParentID: "f1", Name: "Admin"})
	require.NoError(t, err)

	for _, r := range []domain.Request{
		{ID: "r1", CollectionID: "c1", FolderID: "f1", Name: "List", Method: domain.MethodGET, URL: "http://x/users",
			Headers: []domain.KeyValue{{ID: "h1", Key: "Authorization", Value: "REQ-SECRET", IsSecret: true, Enabled: false}},
			Auth:    domain.AuthConfig{Type: domain.AuthBearer, BearerToken: "REQ-BEARER"}},
		{ID: "r2", CollectionID: "c1", FolderID: "f2", Name: "Purge", Method: domain.MethodDELETE, URL: "http://x/purge"},
		{ID: "r3", CollectionID: "c1", Name: "Root", Method: domain.MethodGET, URL: "http://x/"},
	} {
		_, err = svc.SaveRequest(ctx, r)
		require.NoError(t, err)
	}

	return svc, secrets
}

// secretValues lists every value held in the fake keychain.
func secretValues(s memSecrets) []string {
	var out []string
	for _, v := range s {
		out = append(out, v)
	}

	return out
}

func TestDuplicateRequest_CopiesSecretsUnderNewKeys(t *testing.T) {
	ctx := context.Background()
	svc, secrets := duplicateFixture(t)

	dup, err := svc.DuplicateRequest(ctx, "r1")
	require.NoError(t, err)

	assert.NotEqual(t, "r1", dup.ID)
	assert.Equal(t, "List (copy)", dup.Name)
	assert.Equal(t, "f1", dup.FolderID)
	assert.Equal(t, domain.KeychainPlaceholder, dup.Headers[0].Value)
	assert.Equal(t, domain.KeychainPlaceholder, dup.Auth.BearerToken)
	assert.False(t, dup.Headers[0].Enabled, "the disabled flag is preserved")

	// The copy owns its own keychain entries, so deleting it must not break the original.
	assert.NotEqual(t, "r1", dup.ID)
	assert.NotEqual(t, "h1", dup.Headers[0].ID)

	before := len(secretValues(secrets))
	require.NoError(t, svc.DeleteRequest(ctx, dup.ID))
	assert.Less(t, len(secretValues(secrets)), before)
	assert.Contains(t, secretValues(secrets), "REQ-SECRET")
	assert.Contains(t, secretValues(secrets), "REQ-BEARER")
}

func TestDuplicateFolder_CopiesTheSubtree(t *testing.T) {
	ctx := context.Background()
	svc, _ := duplicateFixture(t)

	beforeSnap, err := svc.GetWorkspaceSnapshot(ctx)
	require.NoError(t, err)

	dup, err := svc.DuplicateFolder(ctx, "f1")
	require.NoError(t, err)
	assert.Equal(t, "Users (copy)", dup.Name)
	assert.Equal(t, "", dup.ParentID)

	snap, err := svc.GetWorkspaceSnapshot(ctx)
	require.NoError(t, err)

	var newFolders []domain.Folder

	for _, f := range snap.Folders {
		if f.ID != "f1" && f.ID != "f2" {
			newFolders = append(newFolders, f)
		}
	}

	require.Len(t, newFolders, 2, "the folder and its sub-folder are copied")

	var child domain.Folder

	for _, f := range newFolders {
		if f.ID != dup.ID {
			child = f
		}
	}

	assert.Equal(t, dup.ID, child.ParentID)
	assert.Equal(t, "Admin", child.Name)
	assert.Equal(t, domain.KeychainPlaceholder, dup.SharedHeaders[0].Value)

	copied := 0

	for _, r := range snap.Requests {
		if r.FolderID == dup.ID || r.FolderID == child.ID {
			copied++
		}
	}

	assert.Equal(t, 2, copied)
	assert.Len(t, snap.Requests, len(beforeSnap.Requests)+2, "only the two requests inside the folder were copied")
}

func TestDuplicateCollection_IsIndependentOfTheOriginal(t *testing.T) {
	ctx := context.Background()
	svc, secrets := duplicateFixture(t)

	dup, err := svc.DuplicateCollection(ctx, "c1")
	require.NoError(t, err)

	assert.Equal(t, "API (copy)", dup.Name)
	assert.Empty(t, dup.SchematicaProjectID, "a copy must not stay linked to the sync source")
	assert.Empty(t, dup.SyncMode)
	assert.Equal(t, domain.KeychainPlaceholder, dup.Variables[0].Value)
	assert.Equal(t, domain.KeychainPlaceholder, dup.SharedAuth.BearerToken)

	snap, err := svc.GetWorkspaceSnapshot(ctx)
	require.NoError(t, err)

	var folders, requests int

	for _, f := range snap.Folders {
		if f.CollectionID == dup.ID {
			folders++
		}
	}

	for _, r := range snap.Requests {
		if r.CollectionID == dup.ID {
			requests++
		}
	}

	assert.Equal(t, 2, folders)
	assert.Equal(t, 3, requests)

	require.NoError(t, svc.DeleteCollection(ctx, dup.ID))

	for _, want := range []string{"COL-SECRET", "COL-BEARER", "FOLDER-SECRET", "REQ-SECRET", "REQ-BEARER"} {
		assert.Contains(t, secretValues(secrets), want, "deleting the copy must keep the original's secrets")
	}
}

func TestDuplicate_MissingEntitiesAreReported(t *testing.T) {
	ctx := context.Background()
	svc, _ := duplicateFixture(t)

	_, err := svc.DuplicateRequest(ctx, "nope")
	assert.Error(t, err)

	_, err = svc.DuplicateFolder(ctx, "nope")
	assert.Error(t, err)

	_, err = svc.DuplicateCollection(ctx, "nope")
	assert.Error(t, err)
}

func TestTapaArchive_ExamplesRoundTripAndStayWithTheirRequests(t *testing.T) {
	ctx := context.Background()
	svc, _ := duplicateFixture(t)

	_, err := svc.SaveExample(ctx, domain.RequestExample{
		ID: "ex1", RequestID: "r1", Name: "ok", StatusCode: 200, Body: `{"ok":true,"password":"hunter2"}`,
	})
	require.NoError(t, err)

	archive, err := svc.ExportTapaArchive(ctx)
	require.NoError(t, err)
	assert.NotContains(t, archive, "hunter2")
	assert.Contains(t, archive, `"examples"`)

	// A fresh workspace gets the example back, attached to the same request.
	other, _ := duplicateFixture(t)
	_, err = other.ImportTapaArchive(ctx, archive)
	require.NoError(t, err)

	got, err := other.ws(ctx).ListExamples(ctx, "r1")
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "ok", got[0].Name)
	assert.NotContains(t, got[0].Body, "hunter2")
}

func TestTapaArchive_ExamplesForUnknownRequestsAreIgnored(t *testing.T) {
	ctx := context.Background()
	svc, _ := duplicateFixture(t)

	raw := `{"version":"1.0","collections":[],"folders":[],"requests":[],"environments":[],
		"examples":[{"id":"evil","requestId":"r1","name":"planted","statusCode":200,"body":"x"}]}`

	_, err := svc.ImportTapaArchive(ctx, raw)
	require.NoError(t, err)

	got, err := svc.ws(ctx).ListExamples(ctx, "r1")
	require.NoError(t, err)

	for _, ex := range got {
		assert.NotEqual(t, "planted", ex.Name)
	}
}
