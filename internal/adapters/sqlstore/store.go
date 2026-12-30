package sqlstore

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

const (
	// BackupFilePrefix and BackupFileSuffix name the files BackupTo prunes: only siblings that
	// match are ever deleted, so unrelated files in the directory are never touched.
	BackupFilePrefix = "tapa-backup-"
	BackupFileSuffix = ".sqlite"

	// BackupRetention is how many of the newest backups survive a successful BackupTo.
	BackupRetention = 10
)

// ErrBackupExists is returned when the backup target already exists (VACUUM INTO never overwrites).
var ErrBackupExists = errors.New("backup target already exists")

// Fixed-width 9-digit fractional UTC layout guarantees lexicographic SQL sorting
// matches chronological order regardless of trailing zero nanoseconds.
const fixedTimeLayout = "2006-01-02T15:04:05.000000000Z"

// Store implements WorkspaceStore, HistoryStore, and SettingsStore on any sqlx-compatible
// SQL database (SQLite or PostgreSQL) using sqlx.Rebind for dialect-agnostic queries.
// Store implements ports.BundleSaver so imports are atomic.
var (
	_ ports.BundleSaver  = (*Store)(nil)
	_ ports.EntityLookup = (*Store)(nil)
)

type Store struct {
	db      *sqlx.DB
	backend domain.StorageBackend

	// restoreStage stages a backup file to replace this database on the next start. Only the
	// SQLite opener sets it.
	restoreStage func(ctx context.Context, src string) error

	// settingsMirror is the local bootstrap SQLite store. When set, user settings (including the
	// backend choice and DSN placeholder) are per-machine and live only there.
	settingsMirror *Store
}

// New wraps an initialized sqlx.DB and ensures starter workspace defaults exist.
func New(ctx context.Context, db *sqlx.DB, backend domain.StorageBackend) (*Store, error) {
	s := &Store{db: db, backend: backend}

	if err := s.seedDefaults(ctx); err != nil {
		return nil, err
	}

	return s, nil
}

// SetRestoreStager installs how this store stages a restore from a backup file.
func (s *Store) SetRestoreStager(stage func(ctx context.Context, src string) error) {
	s.restoreStage = stage
}

// StageRestore checks the backup file at src and stages it to replace this database the next time
// TAPA starts. Nothing changes until then. Only the SQLite backend can restore this way.
func (s *Store) StageRestore(ctx context.Context, src string) error {
	if s.restoreStage == nil {
		return errors.New("restoring from a backup file is only available for the SQLite backend; restore a PostgreSQL workspace with pg_restore")
	}

	return s.restoreStage(ctx, src)
}

// AttachSettingsMirror makes the local bootstrap SQLite store the single source of truth for
// user settings while Postgres is active. Settings are per-user preferences and also carry the
// bootstrap fields (backend, DSN placeholder) that must be readable before Postgres opens, so
// they are never read from or written to the shared Postgres row afterwards.
func (s *Store) AttachSettingsMirror(mirror *Store) {
	s.settingsMirror = mirror
}

// BackupTo writes a consistent copy of the SQLite database to path (VACUUM INTO) with mode 0600
// and then prunes older backups next to it. The target must not exist.
func (s *Store) BackupTo(ctx context.Context, path string) error {
	if s.backend != domain.StorageSQLite {
		return errors.New("database backup is only available for the SQLite backend; the PostgreSQL workspace must be backed up with pg_dump (the local settings database is separate)")
	}

	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%w: %s", ErrBackupExists, path)
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create backup directory: %w", err)
	}

	if _, err := s.db.ExecContext(ctx, `VACUUM INTO ?`, path); err != nil {
		return fmt.Errorf("backup sqlite database: %w", err)
	}

	if runtime.GOOS != "windows" {
		if err := os.Chmod(path, 0o600); err != nil {
			return fmt.Errorf("restrict backup permissions: %w", err)
		}
	}

	pruneBackups(dir, BackupRetention)

	return nil
}

// pruneBackups deletes all but the newest keep files named like TAPA backups. Names embed a
// sortable UTC timestamp, so lexical order is chronological order.
func pruneBackups(dir string, keep int) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	var names []string

	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() && strings.HasPrefix(name, BackupFilePrefix) && strings.HasSuffix(name, BackupFileSuffix) {
			names = append(names, name)
		}
	}

	if len(names) <= keep {
		return
	}

	sort.Strings(names)

	for _, name := range names[:len(names)-keep] {
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			log.Printf("sqlstore: prune old backup %s: %v", name, err)
		}
	}
}

// Backend returns the active storage backend identifier.
func (s *Store) Backend() domain.StorageBackend {
	return s.backend
}

// Close closes the underlying database connection pool and any attached settings mirror.
func (s *Store) Close() error {
	err := s.db.Close()

	if s.settingsMirror != nil {
		if mErr := s.settingsMirror.Close(); err == nil {
			err = mErr
		}
	}

	return err
}

func (s *Store) rebind(query string) string {
	return s.db.Rebind(query)
}

// forUpdate returns the row-lock suffix for dialects that need explicit locking inside a
// read-modify-write transaction. SQLite serialises writers through its single connection.
func (s *Store) forUpdate() string {
	if s.backend == domain.StoragePostgres {
		return " FOR UPDATE"
	}

	return ""
}

func boolToInt(b bool) int {
	if b {
		return 1
	}

	return 0
}

func formatTime(t time.Time) string {
	return t.UTC().Format(fixedTimeLayout)
}
