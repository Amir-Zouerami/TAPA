package postgres_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/postgres"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
)

var createTable = regexp.MustCompile(`(?is)CREATE TABLE IF NOT EXISTS (\w+) \((.*?)\n\);`)

// postgresColumns extracts table -> column names from the goose migration SQL.
func postgresColumns(t *testing.T) map[string][]string {
	t.Helper()

	raw, err := postgres.MigrationSQL()
	require.NoError(t, err)

	out := map[string][]string{}

	for _, m := range createTable.FindAllStringSubmatch(raw, -1) {
		var cols []string

		for _, line := range strings.Split(m[2], "\n") {
			fields := strings.Fields(strings.TrimSpace(line))
			if len(fields) == 0 {
				continue
			}

			switch strings.ToUpper(fields[0]) {
			case "FOREIGN", "PRIMARY", "CONSTRAINT", "UNIQUE", "CHECK":
				continue
			}

			cols = append(cols, fields[0])
		}

		sort.Strings(cols)
		out[m[1]] = cols
	}

	return out
}

// TestSchemaParity_SQLiteMatchesPostgresMigrations fails when a column is added to one backend
// and not the other.
func TestSchemaParity_SQLiteMatchesPostgresMigrations(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "parity.sqlite")

	store, err := sqlite.Open(ctx, path)
	require.NoError(t, err)
	require.NoError(t, store.Close())

	raw, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	defer raw.Close()

	pg := postgresColumns(t)
	require.NotEmpty(t, pg)

	for table, want := range pg {
		rows, err := raw.Query(`SELECT name FROM pragma_table_info(?)`, table)
		require.NoError(t, err)

		var got []string

		for rows.Next() {
			var name string
			require.NoError(t, rows.Scan(&name))
			got = append(got, name)
		}

		require.NoError(t, rows.Close())
		sort.Strings(got)

		assert.Equal(t, want, got, "column drift in table %s", table)
	}
}

func TestSchemaParity_IndexesMatch(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "idx.sqlite")

	store, err := sqlite.Open(ctx, path)
	require.NoError(t, err)
	require.NoError(t, store.Close())

	raw, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	defer raw.Close()

	rows, err := raw.Query(`SELECT name FROM sqlite_master WHERE type = 'index' AND name LIKE 'idx_%'`)
	require.NoError(t, err)

	var got []string

	for rows.Next() {
		var name string
		require.NoError(t, rows.Scan(&name))
		got = append(got, name)
	}

	require.NoError(t, rows.Close())

	sqlText, err := postgres.MigrationSQL()
	require.NoError(t, err)

	for _, name := range got {
		assert.Contains(t, sqlText, name, "sqlite index %s missing from the Postgres migrations", name)
	}

	assert.NotEmpty(t, got)
}
