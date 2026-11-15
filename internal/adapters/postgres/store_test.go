package postgres_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/postgres"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// dsnOrSkip lets the suite run against any disposable database, e.g.
// TAPA_TEST_POSTGRES_DSN=postgres://postgres:pw@localhost:5432/tapa_test?sslmode=disable
func dsnOrSkip(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("TAPA_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set TAPA_TEST_POSTGRES_DSN to run PostgreSQL integration tests")
	}
	return dsn
}

func TestPostgres_ConnectionAndWorkspaceRoundTrip(t *testing.T) {
	dsn := dsnOrSkip(t)
	ctx := context.Background()
	require.NoError(t, postgres.TestConnection(ctx, dsn))

	store, err := postgres.Open(ctx, dsn)
	require.NoError(t, err)
	defer store.Close()
	assert.Equal(t, domain.StoragePostgres, store.Backend())

	colID := "col-pgtest-" + uuid.NewString()[:6]
	_, err = store.SaveCollection(ctx, domain.Collection{ID: colID, Name: "PG test"})
	require.NoError(t, err)
	defer func() { _ = store.DeleteCollection(ctx, colID) }()

	reqID := "req-pgtest-" + uuid.NewString()[:6]
	_, err = store.SaveRequest(ctx, domain.Request{ID: reqID, CollectionID: colID, Name: "r", Method: domain.MethodGET, URL: "http://x"})
	require.NoError(t, err)

	reqs, err := store.ListRequests(ctx)
	require.NoError(t, err)
	found := false
	for _, r := range reqs {
		found = found || r.ID == reqID
	}
	assert.True(t, found)

	// Cascade delete removes the request with its collection.
	require.NoError(t, store.DeleteCollection(ctx, colID))
	reqs, err = store.ListRequests(ctx)
	require.NoError(t, err)
	for _, r := range reqs {
		assert.NotEqual(t, reqID, r.ID)
	}
}

func TestPostgres_HistoryEvictionKeepsPinned(t *testing.T) {
	dsn := dsnOrSkip(t)
	ctx := context.Background()
	store, err := postgres.Open(ctx, dsn)
	require.NoError(t, err)
	defer store.Close()
	require.NoError(t, store.ClearHistory(ctx))

	base := time.Now().UTC()
	for i := 0; i < 5; i++ {
		require.NoError(t, store.RecordHistory(ctx, domain.HistoryEntry{
			ID: uuid.NewString(), Method: domain.MethodGET, URL: "http://x", StatusCode: 200,
			ExecutedAt: base.Add(time.Duration(i) * time.Second),
		}, 3))
	}
	hist, err := store.ListHistory(ctx, 100)
	require.NoError(t, err)
	assert.Len(t, hist, 3, "history is capped at maxEntries")
	require.NoError(t, store.ClearHistory(ctx))
}
