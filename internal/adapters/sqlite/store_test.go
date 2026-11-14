package sqlite_test

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

func TestStore_BoundedHistoryEvictionPreservesPinned(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test.sqlite")
	store, err := sqlite.Open(ctx, dbPath)
	require.NoError(t, err)
	defer store.Close()

	// Insert a pinned old entry and 5 unpinned entries with maxEntries = 3
	err = store.RecordHistory(ctx, domain.HistoryEntry{
		ID:         "pinned-1",
		Method:     domain.MethodGET,
		URL:        "https://pinned.example.com",
		StatusCode: 200,
		Pinned:     true,
		ExecutedAt: time.Now().Add(-10 * time.Hour).UTC(),
	}, 3)
	require.NoError(t, err)

	for i := 0; i < 5; i++ {
		err = store.RecordHistory(ctx, domain.HistoryEntry{
			ID:         fmt.Sprintf("hist-%d", i),
			Method:     domain.MethodGET,
			URL:        fmt.Sprintf("https://example.com/%d", i),
			StatusCode: 200,
			ExecutedAt: time.Now().Add(time.Duration(i) * time.Minute).UTC(),
		}, 3)
		require.NoError(t, err)
	}

	entries, err := store.ListHistory(ctx, 100)
	require.NoError(t, err)
	assert.Len(t, entries, 4) // 3 most recent + 1 pinned
	assert.Equal(t, "pinned-1", entries[0].ID)
	assert.True(t, entries[0].Pinned)
}

func TestStore_FoldersAndExamplesCRUD(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "crud.sqlite")
	store, err := sqlite.Open(ctx, dbPath)
	require.NoError(t, err)
	defer store.Close()

	_, err = store.SaveFolder(ctx, domain.Folder{
		ID:           "fld-1",
		CollectionID: "col-starter",
		Name:         "Auth",
	})
	require.NoError(t, err)

	folders, err := store.ListFolders(ctx)
	require.NoError(t, err)
	require.Len(t, folders, 1)
	assert.Equal(t, "Auth", folders[0].Name)

	_, err = store.SaveExample(ctx, domain.RequestExample{
		ID:         "ex-1",
		RequestID:  "req-httpbin-get",
		Name:       "200 OK",
		StatusCode: 200,
		Body:       `{"ok":true}`,
	})
	require.NoError(t, err)

	examples, err := store.ListExamples(ctx, "req-httpbin-get")
	require.NoError(t, err)
	require.Len(t, examples, 1)
	assert.Equal(t, "200 OK", examples[0].Name)
}

func TestSaveBundle_IsAtomic(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "bundle.sqlite"))
	require.NoError(t, err)
	defer store.Close()

	_, err = store.SaveCollection(ctx, domain.Collection{ID: "c1", Name: "Original"})
	require.NoError(t, err)
	_, err = store.SaveRequest(ctx, domain.Request{ID: "r1", CollectionID: "c1", Name: "Original request", Method: domain.MethodGET, URL: "http://x"})
	require.NoError(t, err)

	// The last request points at a collection that does not exist, so the whole bundle must fail.
	err = store.SaveBundle(ctx, ports.WorkspaceBundle{
		Collections: []domain.Collection{{ID: "c1", Name: "Overwritten"}, {ID: "c2", Name: "Brand new"}},
		Requests: []domain.Request{
			{ID: "r1", CollectionID: "c1", Name: "Overwritten request", Method: domain.MethodGET, URL: "http://x"},
			{ID: "r2", CollectionID: "missing", Name: "Orphan", Method: domain.MethodGET, URL: "http://x"},
		},
	})
	require.Error(t, err)

	cols, err := store.ListCollections(ctx)
	require.NoError(t, err)

	names := map[string]string{}
	for _, c := range cols {
		names[c.ID] = c.Name
	}
	assert.Equal(t, "Original", names["c1"], "existing collection must not be half-overwritten")
	assert.NotContains(t, names, "c2", "new collection from the failed bundle must not exist")

	reqs, err := store.ListRequests(ctx)
	require.NoError(t, err)
	for _, r := range reqs {
		if r.ID == "r1" {
			assert.Equal(t, "Original request", r.Name)
		}
	}

	// A valid bundle commits everything.
	require.NoError(t, store.SaveBundle(ctx, ports.WorkspaceBundle{
		Collections: []domain.Collection{{ID: "c3", Name: "Committed"}},
		Requests:    []domain.Request{{ID: "r3", CollectionID: "c3", Name: "ok", Method: domain.MethodGET, URL: "http://x"}},
	}))
}

func TestEntityLookup_ByID(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "lookup.sqlite"))
	require.NoError(t, err)
	defer store.Close()

	_, err = store.SaveCollection(ctx, domain.Collection{ID: "c1", Name: "Col"})
	require.NoError(t, err)
	_, err = store.SaveFolder(ctx, domain.Folder{ID: "f1", CollectionID: "c1", Name: "Fld"})
	require.NoError(t, err)
	_, err = store.SaveRequest(ctx, domain.Request{ID: "r1", CollectionID: "c1", Name: "Req", Method: domain.MethodGET, URL: "http://x"})
	require.NoError(t, err)

	col, err := store.GetCollection(ctx, "c1")
	require.NoError(t, err)
	require.NotNil(t, col)
	assert.Equal(t, "Col", col.Name)

	fld, err := store.GetFolder(ctx, "f1")
	require.NoError(t, err)
	require.NotNil(t, fld)
	assert.Equal(t, "Fld", fld.Name)

	req, err := store.GetRequest(ctx, "r1")
	require.NoError(t, err)
	require.NotNil(t, req)
	assert.Equal(t, "Req", req.Name)

	missing, err := store.GetRequest(ctx, "nope")
	require.NoError(t, err)
	assert.Nil(t, missing, "an absent entity is (nil, nil), not an error")
}
