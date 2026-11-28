package workspaceinit

import (
	"context"
	"errors"
	"log"
	"path/filepath"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/byobsync"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/postgres"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlstore"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/workspaceinit/appdir"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

// ResolveDBPath locates TAPA's SQLite file, isolating development builds in their own
// directory (and file name) so they never touch production data.
func ResolveDBPath() (string, error) {
	dir, err := appdir.Dir()
	if err != nil {
		return "", err
	}

	if appdir.IsDev() {
		return filepath.Join(dir, "tapa_dev.sqlite"), nil
	}

	return filepath.Join(dir, "tapa.sqlite"), nil
}

// OpenDefaultStore opens SQLite WAL by default and switches to PostgreSQL if configured and
// reachable. The local SQLite database always stays open as the bootstrap store: it holds the
// user's settings (backend choice, DSN placeholder) even while Postgres is active.
func OpenDefaultStore(ctx context.Context, secrets ports.SecretStore) (*sqlstore.Store, error) {
	dbPath, err := ResolveDBPath()
	if err != nil {
		return nil, err
	}

	// BYOB replay protection must survive restarts; keep its floor beside the database.
	byobsync.PersistRevisions(filepath.Join(filepath.Dir(dbPath), "byob_revision"))

	sqliteStore, err := sqlite.Open(ctx, dbPath)
	if err != nil {
		return nil, err
	}

	return selectBackend(ctx, sqliteStore, secrets, postgres.Open), nil
}

// postgresOpener abstracts postgres.Open so backend selection can be tested without a server.
type postgresOpener func(ctx context.Context, dsn string) (*sqlstore.Store, error)

// selectBackend returns the Postgres store (with the SQLite store attached as settings mirror)
// when the user chose Postgres and it is reachable, otherwise the SQLite store. Falling back
// never edits the stored settings, so the user's choice and DSN survive a temporary outage.
func selectBackend(ctx context.Context, sqliteStore *sqlstore.Store, secrets ports.SecretStore, open postgresOpener) *sqlstore.Store {
	cfg, err := sqliteStore.GetSettings(ctx)
	if err != nil {
		log.Printf("read bootstrap settings failed (%v), using SQLite WAL", err)

		return sqliteStore
	}

	if cfg.StorageBackend != domain.StoragePostgres || cfg.PostgresDSN == "" {
		return sqliteStore
	}

	dsn := resolveDSN(ctx, cfg.PostgresDSN, secrets)
	if dsn == "" {
		log.Printf("postgres DSN unavailable in keychain, falling back to SQLite WAL")

		return sqliteStore
	}

	pgStore, err := open(ctx, dsn)
	if err != nil {
		log.Printf("postgres unavailable (%v), falling back to SQLite WAL", err)

		return sqliteStore
	}

	pgStore.AttachSettingsMirror(sqliteStore)

	return pgStore
}

// resolveDSN expands the keychain placeholder into the stored DSN; "" means unavailable.
func resolveDSN(ctx context.Context, configured string, secrets ports.SecretStore) string {
	if configured != domain.KeychainPlaceholder {
		return configured
	}

	if secrets == nil {
		return ""
	}

	stored, err := secrets.GetSecret(ctx, domain.PostgresDSNSecretKey)
	if err != nil {
		if !errors.Is(err, ports.ErrSecretNotFound) {
			log.Printf("read postgres DSN from keychain: %v", err)
		}

		return ""
	}

	return stored
}
