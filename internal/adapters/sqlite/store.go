package sqlite

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlstore"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// connectionPragmas are applied by the driver to every connection it opens, so a reconnect
// (bad connection, driver reset) can never silently lose foreign keys or the busy timeout.
var connectionPragmas = []string{
	"journal_mode(WAL)",
	"foreign_keys(1)",
	"busy_timeout(5000)",
	"synchronous(NORMAL)",
}

// Open opens (or creates) a SQLite database at path, enables WAL mode, applies schema
// migrations, restricts file permissions and returns a unified sqlstore.Store.
func Open(ctx context.Context, path string) (*sqlstore.Store, error) {
	// A restore staged during the last run replaces the database before anything opens it.
	applyPendingRestore(ctx, path)

	if err := precreateRestricted(path); err != nil {
		return nil, fmt.Errorf("prepare sqlite file: %w", err)
	}

	db, err := sqlx.Open("sqlite", buildDSN(path))
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	// A single connection serialises writers; the pool must never recycle it, because
	// every connection is configured through the DSN pragmas anyway.
	db.SetMaxOpenConns(1)
	db.SetConnMaxLifetime(0)
	db.SetConnMaxIdleTime(0)

	if err := migrate(ctx, db); err != nil {
		_ = db.Close()

		return nil, err
	}

	store, err := sqlstore.New(ctx, db, domain.StorageSQLite)
	if err != nil {
		_ = db.Close()

		return nil, err
	}

	restrictPermissions(path)

	store.SetRestoreStager(func(ctx context.Context, src string) error {
		return stageRestore(ctx, path, src)
	})

	return store, nil
}

// buildDSN turns a filesystem path into a modernc URI carrying the per-connection pragmas and
// immediate transaction locking (so concurrent processes queue on busy_timeout instead of
// failing on a lock upgrade).
func buildDSN(path string) string {
	query := url.Values{}
	for _, p := range connectionPragmas {
		query.Add("_pragma", p)
	}

	query.Set("_txlock", "immediate")

	if strings.HasPrefix(path, "file:") {
		sep := "?"
		if strings.Contains(path, "?") {
			sep = "&"
		}

		return path + sep + query.Encode()
	}

	slashed := filepath.ToSlash(path)
	if len(slashed) >= 2 && slashed[1] == ':' {
		slashed = "/" + slashed
	}

	u := url.URL{Scheme: "file", Path: slashed, RawQuery: query.Encode()}

	return u.String()
}

// precreateRestricted creates the database file with mode 0600 before SQLite does, so the
// -wal and -shm side files inherit the restricted mode.
func precreateRestricted(path string) error {
	if path == "" || path == ":memory:" || strings.HasPrefix(path, "file:") {
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}

	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}

	return f.Close()
}

// restrictPermissions forces 0600 on the database and its WAL side files (best effort).
func restrictPermissions(path string) {
	if runtime.GOOS == "windows" || path == "" || path == ":memory:" || strings.HasPrefix(path, "file:") {
		return
	}

	for _, suffix := range []string{"", "-wal", "-shm"} {
		_ = os.Chmod(path+suffix, 0o600)
	}
}
