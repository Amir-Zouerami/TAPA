package postgres

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlstore"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

//go:embed migrations/*.sql
var embedMigrations embed.FS

const (
	maxOpenConns    = 8
	maxIdleConns    = 4
	connMaxLifetime = 30 * time.Minute
	connMaxIdleTime = 5 * time.Minute
)

// Open connects to PostgreSQL using pgx/v5, verifies connectivity, runs goose migrations
// (serialised across clients with an advisory lock), and returns a unified sqlstore.Store.
func Open(ctx context.Context, dsn string) (*sqlstore.Store, error) {
	db, err := sqlx.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}

	db.SetMaxOpenConns(maxOpenConns)
	db.SetMaxIdleConns(maxIdleConns)
	db.SetConnMaxLifetime(connMaxLifetime)
	db.SetConnMaxIdleTime(connMaxIdleTime)

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()

		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	if err := migrateUp(ctx, db); err != nil {
		_ = db.Close()

		return nil, fmt.Errorf("run postgres migrations: %w", err)
	}

	store, err := sqlstore.New(ctx, db, domain.StoragePostgres)
	if err != nil {
		_ = db.Close()

		return nil, err
	}

	return store, nil
}

// migrateUp applies pending migrations through a goose Provider, which keeps no package-level
// state (safe for concurrent Open calls) and holds a Postgres advisory lock while migrating so
// several clients starting at once cannot interleave.
func migrateUp(ctx context.Context, db *sqlx.DB) error {
	migrationsFS, err := fs.Sub(embedMigrations, "migrations")
	if err != nil {
		return err
	}

	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return err
	}

	provider, err := goose.NewProvider(goose.DialectPostgres, db.DB, migrationsFS, goose.WithSessionLocker(locker))
	if err != nil {
		return err
	}

	_, err = provider.Up(ctx)

	return err
}

// TestConnection validates a PostgreSQL DSN without mutating workspace state.
func TestConnection(ctx context.Context, dsn string) error {
	db, err := sqlx.Open("pgx", dsn)
	if err != nil {
		return err
	}

	defer db.Close()

	return db.PingContext(ctx)
}
