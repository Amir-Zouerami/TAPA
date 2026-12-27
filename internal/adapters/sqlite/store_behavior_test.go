package sqlite_test

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlstore"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func openStore(t *testing.T) (*sqlstore.Store, string) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "tapa.sqlite")
	store, err := sqlite.Open(context.Background(), path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })

	return store, path
}

func rawExec(t *testing.T, path string, stmts ...string) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	for _, s := range stmts {
		_, err := db.Exec(s)
		require.NoError(t, err, s)
	}

	return db
}

func TestDeleteFolder_RemovesSubtreeAndDetachesRequests(t *testing.T) {
	ctx := context.Background()
	store, _ := openStore(t)

	for _, f := range []domain.Folder{
		{ID: "f-root", CollectionID: "col-starter", Name: "root"},
		{ID: "f-child", CollectionID: "col-starter", ParentID: "f-root", Name: "child"},
		{ID: "f-other", CollectionID: "col-starter", Name: "other"},
	} {
		_, err := store.SaveFolder(ctx, f)
		require.NoError(t, err)
	}

	for id, folder := range map[string]string{"r-in-child": "f-child", "r-in-other": "f-other"} {
		_, err := store.SaveRequest(ctx, domain.Request{
			ID: id, CollectionID: "col-starter", FolderID: folder, Name: id,
			Method: domain.MethodGET, URL: "https://x.test", Body: "keep-me",
		})
		require.NoError(t, err)
	}

	require.NoError(t, store.DeleteFolder(ctx, "f-root"))

	folders, err := store.ListFolders(ctx)
	require.NoError(t, err)
	require.Len(t, folders, 1)
	assert.Equal(t, "f-other", folders[0].ID)

	reqs, err := store.ListRequests(ctx)
	require.NoError(t, err)

	byID := map[string]domain.Request{}
	for _, r := range reqs {
		byID[r.ID] = r
	}

	assert.Equal(t, "", byID["r-in-child"].FolderID, "request must move to the collection root")
	assert.Equal(t, "keep-me", byID["r-in-child"].Body, "payload fields must survive the detach")
	assert.Equal(t, "f-other", byID["r-in-other"].FolderID)
}

func TestDeleteCollection_CascadesToChildren(t *testing.T) {
	ctx := context.Background()
	store, _ := openStore(t)

	require.NoError(t, store.DeleteCollection(ctx, "col-starter"))

	reqs, err := store.ListRequests(ctx)
	require.NoError(t, err)
	assert.Empty(t, reqs, "foreign keys must cascade deletes to requests")
}

func TestForeignKeysSurviveConnectionRecycling(t *testing.T) {
	// The pragmas live in the DSN, so a brand-new connection must still enforce them.
	path := filepath.Join(t.TempDir(), "fk.sqlite")
	store, err := sqlite.Open(context.Background(), path)
	require.NoError(t, err)
	require.NoError(t, store.Close())

	store, err = sqlite.Open(context.Background(), path)
	require.NoError(t, err)
	defer store.Close()

	_, err = store.SaveExample(context.Background(), domain.RequestExample{ID: "ex", RequestID: "no-such-request", Name: "x"})
	require.Error(t, err, "foreign_keys must be ON for every connection")
}

func TestHistory_PinToggleClearAndLimits(t *testing.T) {
	ctx := context.Background()
	store, _ := openStore(t)
	base := time.Now().UTC()

	for i := 0; i < 5; i++ {
		require.NoError(t, store.RecordHistory(ctx, domain.HistoryEntry{
			ID: fmt.Sprintf("h-%d", i), Method: domain.MethodGET, URL: "https://x.test", StatusCode: 200,
			ExecutedAt: base.Add(time.Duration(i) * time.Second),
		}, 100))
	}

	pinned, err := store.ToggleHistoryPin(ctx, "h-0")
	require.NoError(t, err)
	assert.True(t, pinned.Pinned)

	require.NoError(t, store.ClearHistory(ctx))

	entries, err := store.ListHistory(ctx, 10)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, "h-0", entries[0].ID)

	_, err = store.ToggleHistoryPin(ctx, "missing")
	assert.ErrorIs(t, err, sql.ErrNoRows)
}

func TestHistory_ManyPinsDoNotCrowdOutRecentEntries(t *testing.T) {
	ctx := context.Background()
	store, _ := openStore(t)
	base := time.Now().UTC().Add(-time.Hour)

	for i := 0; i < 5; i++ {
		require.NoError(t, store.RecordHistory(ctx, domain.HistoryEntry{
			ID: fmt.Sprintf("p-%d", i), Method: domain.MethodGET, URL: "https://x.test", StatusCode: 200,
			Pinned: true, ExecutedAt: base.Add(time.Duration(i) * time.Second),
		}, 3))
	}

	for i := 0; i < 3; i++ {
		require.NoError(t, store.RecordHistory(ctx, domain.HistoryEntry{
			ID: fmt.Sprintf("r-%d", i), Method: domain.MethodGET, URL: "https://x.test", StatusCode: 200,
			ExecutedAt: time.Now().UTC().Add(time.Duration(i) * time.Second),
		}, 3))
	}

	entries, err := store.ListHistory(ctx, 3)
	require.NoError(t, err)
	assert.Len(t, entries, 8, "5 pinned plus 3 recent even though limit == 3")
}

func TestHistory_PinLimitEnforced(t *testing.T) {
	ctx := context.Background()
	store, _ := openStore(t)

	for i := 0; i < sqlstore.MaxPinnedHistory+1; i++ {
		require.NoError(t, store.RecordHistory(ctx, domain.HistoryEntry{
			ID: fmt.Sprintf("h-%d", i), Method: domain.MethodGET, URL: "https://x.test", StatusCode: 200,
			ExecutedAt: time.Now().UTC().Add(time.Duration(i) * time.Millisecond),
		}, 1000))
	}

	for i := 0; i < sqlstore.MaxPinnedHistory; i++ {
		_, err := store.ToggleHistoryPin(ctx, fmt.Sprintf("h-%d", i))
		require.NoError(t, err)
	}

	_, err := store.ToggleHistoryPin(ctx, fmt.Sprintf("h-%d", sqlstore.MaxPinnedHistory))
	assert.ErrorIs(t, err, sqlstore.ErrPinLimit)
}

func TestBackupTo_SuccessExistingTargetAndPruning(t *testing.T) {
	ctx := context.Background()
	store, _ := openStore(t)
	dir := filepath.Join(t.TempDir(), "backups")

	first := filepath.Join(dir, sqlstore.BackupFilePrefix+"20230101-000000"+sqlstore.BackupFileSuffix)
	require.NoError(t, store.BackupTo(ctx, first))

	info, err := os.Stat(first)
	require.NoError(t, err)

	if runtime.GOOS != "windows" {
		assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	}

	err = store.BackupTo(ctx, first)
	require.ErrorIs(t, err, sqlstore.ErrBackupExists)

	bystander := filepath.Join(dir, "notes.txt")
	require.NoError(t, os.WriteFile(bystander, []byte("keep"), 0o600))

	for i := 1; i <= sqlstore.BackupRetention+3; i++ {
		name := fmt.Sprintf("%s2024%04d-000000%s", sqlstore.BackupFilePrefix, i, sqlstore.BackupFileSuffix)
		require.NoError(t, store.BackupTo(ctx, filepath.Join(dir, name)))
	}

	matches, err := filepath.Glob(filepath.Join(dir, sqlstore.BackupFilePrefix+"*"))
	require.NoError(t, err)
	assert.Len(t, matches, sqlstore.BackupRetention)
	assert.FileExists(t, bystander)
	assert.NoFileExists(t, first, "oldest backup is pruned")
}

func TestSettingsMirror_KeepsBootstrapFieldsLocalAndSharedRowUntouched(t *testing.T) {
	ctx := context.Background()
	shared, _ := openStore(t)
	local, _ := openStore(t)

	sharedBefore, err := shared.GetSettings(ctx)
	require.NoError(t, err)

	chosen := domain.DefaultSettings()
	chosen.StorageBackend = domain.StoragePostgres
	chosen.PostgresDSN = domain.KeychainPlaceholder
	_, err = local.SaveSettings(ctx, chosen)
	require.NoError(t, err)

	// "shared" stands in for the Postgres store that was just seeded with defaults.
	shared.AttachSettingsMirror(local)

	got, err := shared.GetSettings(ctx)
	require.NoError(t, err)
	assert.Equal(t, domain.StoragePostgres, got.StorageBackend, "backend choice must come from the local bootstrap store")
	assert.Equal(t, domain.KeychainPlaceholder, got.PostgresDSN)

	chosen.Theme = domain.ThemeLight
	_, err = shared.SaveSettings(ctx, chosen)
	require.NoError(t, err)

	localAfter, err := local.GetSettings(ctx)
	require.NoError(t, err)
	assert.Equal(t, domain.ThemeLight, localAfter.Theme)

	// Detach the mirror to read the shared row directly: it must be unchanged.
	shared.AttachSettingsMirror(nil)
	sharedAfter, err := shared.GetSettings(ctx)
	require.NoError(t, err)
	assert.Equal(t, sharedBefore, sharedAfter)
}

func TestOpen_MigratesHistoryToDetailsAndIsIdempotent(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "v4.sqlite")

	// Build a v4 database by hand: history rows keep everything in payload_json.
	store, err := sqlite.Open(ctx, path)
	require.NoError(t, err)
	require.NoError(t, store.Close())

	rawExec(t, path,
		`DROP INDEX idx_history_pinned_executed`,
		`DROP TABLE history_details`,
		`DROP TABLE request_history`,
		`CREATE TABLE request_history (id TEXT PRIMARY KEY, request_id TEXT NOT NULL DEFAULT '', method TEXT NOT NULL, url TEXT NOT NULL, status_code INTEGER NOT NULL, duration_ms REAL NOT NULL, size_bytes INTEGER NOT NULL, pinned INTEGER NOT NULL DEFAULT 0, payload_json TEXT NOT NULL DEFAULT '', executed_at TEXT NOT NULL)`,
		`CREATE INDEX idx_history_pinned_executed ON request_history (pinned, executed_at)`,
		`INSERT INTO request_history VALUES ('h1', 'r1', 'GET', 'https://x', 200, 12.5, 40, 1, '{"resolvedUrl":"https://x/1","responseStatusText":"OK","requestSnapshot":"{\"id\":\"r1\"}"}', '2024-01-01T00:00:00.000000000Z')`,
		`INSERT INTO request_history VALUES ('h2', '', 'GET', 'https://y', 500, 1, 1, 0, '', '2024-01-02T00:00:00.000000000Z')`,
		`PRAGMA user_version = 4`,
	)

	store, err = sqlite.Open(ctx, path)
	require.NoError(t, err)

	list, err := store.ListHistory(ctx, 10)
	require.NoError(t, err)
	require.Len(t, list, 2)
	assert.Equal(t, "h1", list[0].ID, "pinned first")
	assert.True(t, list[0].Pinned)
	assert.Equal(t, "https://x/1", list[0].ResolvedURL)
	assert.Equal(t, "OK", list[0].ResponseStatusText)
	assert.Empty(t, list[0].RequestSnapshot, "lists leave the heavy parts out")

	full, err := store.GetHistory(ctx, "h1")
	require.NoError(t, err)
	assert.JSONEq(t, `{"id":"r1"}`, full.RequestSnapshot)

	require.NoError(t, store.Close())

	db := rawExec(t, path)

	var version int
	require.NoError(t, db.QueryRow(`PRAGMA user_version`).Scan(&version))
	assert.Equal(t, 5, version)

	again, err := sqlite.Open(ctx, path)
	require.NoError(t, err)
	require.NoError(t, again.Close())
}

func TestHistory_StoresResponseAndEvictsDetails(t *testing.T) {
	ctx := context.Background()
	store, path := openStore(t)

	for i, id := range []string{"a", "b", "c"} {
		require.NoError(t, store.RecordHistory(ctx, domain.HistoryEntry{
			ID: id, Method: domain.MethodGET, URL: "u", RequestSnapshot: "{}",
			Response:   &domain.ExecutionResult{StatusCode: 200, Body: "body-" + id},
			ExecutedAt: time.Date(2025, 1, 1+i, 0, 0, 0, 0, time.UTC),
		}, 2))
	}

	got, err := store.GetHistory(ctx, "c")
	require.NoError(t, err)
	require.NotNil(t, got.Response)
	assert.Equal(t, "body-c", got.Response.Body)

	_, err = store.GetHistory(ctx, "a")
	assert.Error(t, err, "evicted")

	var n int
	require.NoError(t, rawExec(t, path).QueryRow(`SELECT COUNT(*) FROM history_details`).Scan(&n))
	assert.Equal(t, 2, n, "details are evicted with their entry")
}

func TestCorruptPayloadFallsBackToColumnsWithoutHidingRows(t *testing.T) {
	ctx := context.Background()
	store, path := openStore(t)

	rawExec(t, path,
		`UPDATE requests SET payload_json = '{broken' WHERE id = 'req-httpbin-get'`,
		`UPDATE environments SET payload_json = '{broken'`,
	)

	reqs, err := store.ListRequests(ctx)
	require.NoError(t, err)

	var found bool

	for _, r := range reqs {
		if r.ID == "req-httpbin-get" {
			found = true
			assert.Equal(t, "Echo GET Request", r.Name)
		}
	}

	assert.True(t, found, "a corrupt request row must stay visible via its column data")

	envs, err := store.ListEnvironments(ctx)
	require.NoError(t, err)
	assert.Empty(t, envs, "unreadable environment rows are skipped (and logged)")
}

func TestConcurrentReadersAndWritersDoNotDeadlock(t *testing.T) {
	store, _ := openStore(t)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	var wg sync.WaitGroup

	errs := make(chan error, 64)

	for w := 0; w < 4; w++ {
		wg.Add(1)

		go func(w int) {
			defer wg.Done()

			for i := 0; i < 15; i++ {
				id := fmt.Sprintf("h-%d-%d", w, i)

				if err := store.RecordHistory(ctx, domain.HistoryEntry{ID: id, Method: domain.MethodGET, URL: "u", ExecutedAt: time.Now().UTC()}, 20); err != nil {
					errs <- err

					return
				}

				if _, err := store.ToggleHistoryPin(ctx, id); err != nil {
					errs <- err

					return
				}

				if _, err := store.ListHistory(ctx, 20); err != nil {
					errs <- err

					return
				}

				if _, err := store.SaveFolder(ctx, domain.Folder{ID: "f-" + id, CollectionID: "col-starter", Name: "f"}); err != nil {
					errs <- err

					return
				}

				if err := store.DeleteFolder(ctx, "f-"+id); err != nil {
					errs <- err

					return
				}
			}
		}(w)
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		require.NoError(t, err)
	}
}

func TestOpen_RestrictsDatabasePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permissions only")
	}

	_, path := openStore(t)

	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
}

func TestOpen_RefusesADatabaseFromANewerTapa(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "future.sqlite")

	store, err := sqlite.Open(ctx, path)
	require.NoError(t, err)
	require.NoError(t, store.Close())

	rawExec(t, path, `PRAGMA user_version = 999`)

	_, err = sqlite.Open(ctx, path)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "newer TAPA")
}
