package workspaceinit

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlstore"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

func TestSelectBackendAndResolveDSN(t *testing.T) {
	ctx := context.Background()
	secrets := &memSecretStore{data: map[string]string{
		domain.PostgresDSNSecretKey: "postgres://user:pass@localhost:5432/tapa",
	}}

	// resolveDSN returns literal DSNs, resolves keychain placeholder, and handles nil/missing.
	assert.Equal(t, "postgres://literal", resolveDSN(ctx, "postgres://literal", secrets))
	assert.Equal(t, "postgres://user:pass@localhost:5432/tapa", resolveDSN(ctx, domain.KeychainPlaceholder, secrets))
	assert.Equal(t, "", resolveDSN(ctx, domain.KeychainPlaceholder, nil))
	assert.Equal(t, "", resolveDSN(ctx, domain.KeychainPlaceholder, &memSecretStore{data: map[string]string{}}))

	// selectBackend returns SQLite when backend is sqlite.
	sqliteStore, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "boot.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqliteStore.Close() })

	opened := false
	got := selectBackend(ctx, sqliteStore, secrets, func(_ context.Context, _ string) (*sqlstore.Store, error) {
		opened = true
		return nil, errors.New("should not be called")
	})
	assert.Same(t, sqliteStore, got)
	assert.False(t, opened)

	// Switch settings to Postgres with placeholder DSN.
	cfg, err := sqliteStore.GetSettings(ctx)
	require.NoError(t, err)
	cfg.StorageBackend = domain.StoragePostgres
	cfg.PostgresDSN = domain.KeychainPlaceholder
	_, err = sqliteStore.SaveSettings(ctx, cfg)
	require.NoError(t, err)

	// Unavailable keychain DSN falls back to SQLite without changing settings.
	got = selectBackend(ctx, sqliteStore, nil, func(_ context.Context, _ string) (*sqlstore.Store, error) {
		return nil, errors.New("unexpected")
	})
	assert.Same(t, sqliteStore, got)

	// Postgres open error falls back to SQLite.
	got = selectBackend(ctx, sqliteStore, secrets, func(_ context.Context, dsn string) (*sqlstore.Store, error) {
		assert.Equal(t, "postgres://user:pass@localhost:5432/tapa", dsn)
		return nil, errors.New("connection refused")
	})
	assert.Same(t, sqliteStore, got)

	// Postgres open success returns the Postgres store with SQLite mirror attached.
	pgFake, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "pg-fake.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = pgFake.Close() })

	got = selectBackend(ctx, sqliteStore, secrets, func(_ context.Context, _ string) (*sqlstore.Store, error) {
		return pgFake, nil
	})
	assert.Same(t, pgFake, got)

	// Ensure ErrSecretNotFound path does not panic or return bogus value.
	notFound := &errSecretStore{err: ports.ErrSecretNotFound}
	assert.Equal(t, "", resolveDSN(ctx, domain.KeychainPlaceholder, notFound))
}

type errSecretStore struct{ err error }

func (e *errSecretStore) GetSecret(context.Context, string) (string, error) { return "", e.err }
func (e *errSecretStore) SetSecret(context.Context, string, string) error   { return e.err }
func (e *errSecretStore) DeleteSecret(context.Context, string) error        { return e.err }
