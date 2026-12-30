package sqlite

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
)

// pendingRestoreSuffix names the staged copy next to a database: "tapa.sqlite.restore". A restore
// cannot replace a database that is open, so it is staged now and swapped in when TAPA next starts.
const pendingRestoreSuffix = ".restore"

// ErrNotATapaBackup is returned for a file that is not a readable TAPA database.
var ErrNotATapaBackup = errors.New("that file is not a TAPA backup")

// ValidateBackup opens path read-only and checks that it is an intact TAPA database this version
// can use. It never changes the file.
func ValidateBackup(ctx context.Context, path string) error {
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("%w: it cannot be read", ErrNotATapaBackup)
	}

	query := url.Values{}
	query.Set("mode", "ro")
	query.Set("immutable", "1")

	slashed := filepath.ToSlash(path)
	if len(slashed) >= 2 && slashed[1] == ':' {
		slashed = "/" + slashed
	}

	u := url.URL{Scheme: "file", Path: slashed, RawQuery: query.Encode()}

	db, err := sqlx.Open("sqlite", u.String())
	if err != nil {
		return fmt.Errorf("%w: %v", ErrNotATapaBackup, err)
	}

	defer func() { _ = db.Close() }()

	var verdict string
	if err := db.GetContext(ctx, &verdict, `PRAGMA integrity_check`); err != nil {
		return fmt.Errorf("%w: it is not a SQLite database", ErrNotATapaBackup)
	}

	if verdict != "ok" {
		return fmt.Errorf("%w: it is damaged (%s)", ErrNotATapaBackup, verdict)
	}

	var tables int
	if err := db.GetContext(ctx, &tables, `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name IN ('collections', 'requests', 'user_settings')`); err != nil || tables < 3 {
		return fmt.Errorf("%w: it has no TAPA data in it", ErrNotATapaBackup)
	}

	var version int
	if err := db.GetContext(ctx, &version, `PRAGMA user_version`); err != nil {
		return fmt.Errorf("%w: its version cannot be read", ErrNotATapaBackup)
	}

	if latest := migrations[len(migrations)-1].version; version > latest {
		return fmt.Errorf("that backup was made by a newer TAPA (schema v%d, this one reads up to v%d): update TAPA first", version, latest)
	}

	return nil
}

// stageRestore checks src and copies it next to the live database as the pending restore.
func stageRestore(ctx context.Context, livePath, src string) error {
	if err := ValidateBackup(ctx, src); err != nil {
		return err
	}

	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("read the backup: %w", err)
	}

	defer func() { _ = in.Close() }()

	pending := livePath + pendingRestoreSuffix
	tmp := pending + ".tmp"

	out, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("stage the restore: %w", err)
	}

	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(tmp)

		return fmt.Errorf("stage the restore: %w", err)
	}

	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)

		return fmt.Errorf("stage the restore: %w", err)
	}

	if err := os.Rename(tmp, pending); err != nil {
		_ = os.Remove(tmp)

		return fmt.Errorf("stage the restore: %w", err)
	}

	return nil
}

// applyPendingRestore swaps a staged restore in for the database at path. The data being replaced
// is first kept as backups/tapa-before-restore-<time>.sqlite beside it. A restore that cannot be
// applied is set aside as "<path>.restore-failed" so the app still starts on the data it had.
func applyPendingRestore(ctx context.Context, path string) {
	pending := path + pendingRestoreSuffix
	if _, err := os.Stat(pending); err != nil {
		return
	}

	fail := func(err error) {
		log.Printf("restore from backup not applied: %v", err)
		_ = os.Rename(pending, path+".restore-failed")
	}

	if err := ValidateBackup(ctx, pending); err != nil {
		fail(err)

		return
	}

	if _, err := os.Stat(path); err == nil {
		dir := filepath.Join(filepath.Dir(path), "backups")
		if err := os.MkdirAll(dir, 0o700); err != nil {
			fail(fmt.Errorf("keep the current data: %w", err))

			return
		}

		keep := filepath.Join(dir, "tapa-before-restore-"+time.Now().UTC().Format("20060102-150405")+".sqlite")

		live, err := sqlx.Open("sqlite", buildDSN(path))
		if err != nil {
			fail(fmt.Errorf("keep the current data: %w", err))

			return
		}

		// Folding the write-ahead log in also shows whether another process (the CLI, a second
		// window) still has the database open; swapping the file under it would corrupt it.
		var busy, frames, folded int
		if err := live.QueryRowxContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`).Scan(&busy, &frames, &folded); err == nil && busy != 0 {
			_ = live.Close()

			log.Printf("restore from backup waits: the database is in use by another TAPA process; it is applied on a later start")

			return
		}

		_, err = live.ExecContext(ctx, `VACUUM INTO ?`, keep)
		_ = live.Close()

		if err != nil {
			fail(fmt.Errorf("keep the current data: %w", err))

			return
		}
	}

	for _, side := range []string{"-wal", "-shm"} {
		if err := os.Remove(path + side); err != nil && !errors.Is(err, os.ErrNotExist) {
			fail(fmt.Errorf("clear %s: %w", strings.TrimPrefix(side, "-"), err))

			return
		}
	}

	if err := os.Rename(pending, path); err != nil {
		fail(fmt.Errorf("put the backup in place: %w", err))
	}
}
