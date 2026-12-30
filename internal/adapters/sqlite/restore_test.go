package sqlite_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func collectionNames(t *testing.T, path string) []string {
	t.Helper()

	store, err := sqlite.Open(context.Background(), path)
	require.NoError(t, err)

	defer store.Close()

	cols, err := store.ListCollections(context.Background())
	require.NoError(t, err)

	names := make([]string, 0, len(cols))
	for _, c := range cols {
		names = append(names, c.Name)
	}

	return names
}

func makeBackupWith(t *testing.T, name string) string {
	t.Helper()

	ctx := context.Background()
	src := filepath.Join(t.TempDir(), "src.sqlite")

	store, err := sqlite.Open(ctx, src)
	require.NoError(t, err)

	_, err = store.SaveCollection(ctx, domain.Collection{ID: "c1", Name: name})
	require.NoError(t, err)

	backup := filepath.Join(t.TempDir(), "backup.sqlite")
	require.NoError(t, store.BackupTo(ctx, backup))
	require.NoError(t, store.Close())

	return backup
}

func TestValidateBackupAcceptsARealBackup(t *testing.T) {
	require.NoError(t, sqlite.ValidateBackup(context.Background(), makeBackupWith(t, "Old")))
}

func TestValidateBackupRefusesOtherFiles(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()

	text := filepath.Join(dir, "notes.sqlite")
	require.NoError(t, os.WriteFile(text, []byte("just some text, not a database"), 0o600))
	assert.ErrorIs(t, sqlite.ValidateBackup(ctx, text), sqlite.ErrNotATapaBackup)

	assert.ErrorIs(t, sqlite.ValidateBackup(ctx, filepath.Join(dir, "missing.sqlite")), sqlite.ErrNotATapaBackup)

	other := filepath.Join(dir, "other.sqlite")
	rawExec(t, other, `CREATE TABLE people (id INTEGER)`)
	assert.ErrorIs(t, sqlite.ValidateBackup(ctx, other), sqlite.ErrNotATapaBackup)
}

func TestValidateBackupRefusesANewerSchema(t *testing.T) {
	backup := makeBackupWith(t, "Old")
	rawExec(t, backup, `PRAGMA user_version = 999`)

	err := sqlite.ValidateBackup(context.Background(), backup)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "newer TAPA")
}

func TestStagedRestoreReplacesTheDatabaseOnTheNextStartAndKeepsTheOldData(t *testing.T) {
	ctx := context.Background()
	live := filepath.Join(t.TempDir(), "tapa.sqlite")

	store, err := sqlite.Open(ctx, live)
	require.NoError(t, err)
	_, err = store.SaveCollection(ctx, domain.Collection{ID: "live-1", Name: "Live data"})
	require.NoError(t, err)

	backup := makeBackupWith(t, "From the backup")
	require.NoError(t, store.StageRestore(ctx, backup))

	// Staging changes nothing yet.
	cols, err := store.ListCollections(ctx)
	require.NoError(t, err)
	live1 := make([]string, 0, len(cols))
	for _, c := range cols {
		live1 = append(live1, c.Name)
	}
	assert.Contains(t, live1, "Live data")
	assert.NotContains(t, live1, "From the backup")
	require.NoError(t, store.Close())

	restored := collectionNames(t, live)
	assert.Contains(t, restored, "From the backup")
	assert.NotContains(t, restored, "Live data")

	kept, err := filepath.Glob(filepath.Join(filepath.Dir(live), "backups", "tapa-before-restore-*.sqlite"))
	require.NoError(t, err)
	require.Len(t, kept, 1, "the data that was replaced is kept")
	assert.Contains(t, collectionNames(t, kept[0]), "Live data")

	_, err = os.Stat(live + ".restore")
	assert.True(t, os.IsNotExist(err), "the staged file is consumed")
}

func TestStageRestoreRefusesABadFileAndStagesNothing(t *testing.T) {
	ctx := context.Background()
	live := filepath.Join(t.TempDir(), "tapa.sqlite")

	store, err := sqlite.Open(ctx, live)
	require.NoError(t, err)

	defer store.Close()

	bad := filepath.Join(t.TempDir(), "bad.sqlite")
	require.NoError(t, os.WriteFile(bad, []byte("nope"), 0o600))

	require.Error(t, store.StageRestore(ctx, bad))

	_, err = os.Stat(live + ".restore")
	assert.True(t, os.IsNotExist(err))
}

func TestAPendingRestoreThatIsDamagedIsSetAsideAndTheAppStillStarts(t *testing.T) {
	ctx := context.Background()
	live := filepath.Join(t.TempDir(), "tapa.sqlite")

	store, err := sqlite.Open(ctx, live)
	require.NoError(t, err)
	_, err = store.SaveCollection(ctx, domain.Collection{ID: "c1", Name: "Kept"})
	require.NoError(t, err)
	require.NoError(t, store.Close())

	require.NoError(t, os.WriteFile(live+".restore", []byte("garbage"), 0o600))

	assert.Contains(t, collectionNames(t, live), "Kept")

	_, err = os.Stat(live + ".restore-failed")
	assert.NoError(t, err, "the unusable file is set aside, not retried forever")
}

func TestARestoreWaitsWhileAnotherProcessHasTheDatabaseOpen(t *testing.T) {
	ctx := context.Background()
	live := filepath.Join(t.TempDir(), "tapa.sqlite")

	store, err := sqlite.Open(ctx, live)
	require.NoError(t, err)
	_, err = store.SaveCollection(ctx, domain.Collection{ID: "live-1", Name: "Live data"})
	require.NoError(t, err)
	require.NoError(t, store.StageRestore(ctx, makeBackupWith(t, "From the backup")))

	// Another process is in the middle of reading the database.
	other, err := sql.Open("sqlite", live)
	require.NoError(t, err)

	t.Cleanup(func() { _ = other.Close() })

	tx, err := other.BeginTx(ctx, nil)
	require.NoError(t, err)

	var n int
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM collections`).Scan(&n))

	// Starting now must not swap the file under that reader: the restore stays queued.
	second, err := sqlite.Open(ctx, live)
	require.NoError(t, err)

	_, statErr := os.Stat(live + ".restore")
	assert.NoError(t, statErr, "the restore is still queued")

	cols, err := second.ListCollections(ctx)
	require.NoError(t, err)

	names := make([]string, 0, len(cols))
	for _, c := range cols {
		names = append(names, c.Name)
	}

	assert.Contains(t, names, "Live data")

	require.NoError(t, tx.Rollback())
	require.NoError(t, second.Close())
	require.NoError(t, store.Close())
	require.NoError(t, other.Close())

	assert.Contains(t, collectionNames(t, live), "From the backup")
}
