package postgres

import (
	"io/fs"
	"sort"
	"strings"
)

// MigrationSQL returns the concatenated embedded migration scripts in version order. It exists
// so tests can compare the Postgres schema with the SQLite one without a live database.
func MigrationSQL() (string, error) {
	entries, err := fs.ReadDir(embedMigrations, "migrations")
	if err != nil {
		return "", err
	}

	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}

	sort.Strings(names)

	var sb strings.Builder

	for _, name := range names {
		raw, err := fs.ReadFile(embedMigrations, "migrations/"+name)
		if err != nil {
			return "", err
		}

		sb.Write(raw)
		sb.WriteString("\n")
	}

	return sb.String(), nil
}
