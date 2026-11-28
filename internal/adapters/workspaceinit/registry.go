package workspaceinit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/byobsync"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/keyring"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/postgres"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlstore"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/workspaceinit/appdir"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

const registryFileName = "workspaces.json"

var validWorkspaceID = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

// ErrInvalidWorkspaceID is returned when a workspace identifier contains disallowed characters.
var ErrInvalidWorkspaceID = errors.New("invalid workspace id")

// ValidateWorkspaceID ensures workspace IDs are safe path segments.
func ValidateWorkspaceID(id string) error {
	if !validWorkspaceID.MatchString(id) {
		return fmt.Errorf("%w: %q", ErrInvalidWorkspaceID, id)
	}

	return nil
}

// DefaultRegistry returns the initial single-workspace registry.
func DefaultRegistry() domain.WorkspaceListState {
	return domain.WorkspaceListState{
		ActiveID: domain.DefaultWorkspaceID,
		Profiles: []domain.WorkspaceProfile{
			{
				ID:        domain.DefaultWorkspaceID,
				Name:      "Default Workspace",
				CreatedAt: time.Now().UTC().Format(time.RFC3339),
			},
		},
	}
}

func registryPath() (string, error) {
	dir, err := appdir.Dir()
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, registryFileName), nil
}

// LoadRegistry reads workspaces.json from the app directory, returning a default
// single-workspace registry if none exists yet.
func LoadRegistry() (domain.WorkspaceListState, error) {
	path, err := registryPath()
	if err != nil {
		return domain.WorkspaceListState{}, err
	}

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return DefaultRegistry(), nil
	}

	if err != nil {
		return domain.WorkspaceListState{}, fmt.Errorf("read workspace registry: %w", err)
	}

	var state domain.WorkspaceListState
	if err := json.Unmarshal(data, &state); err != nil {
		return domain.WorkspaceListState{}, fmt.Errorf("parse workspace registry: %w", err)
	}

	if len(state.Profiles) == 0 {
		return DefaultRegistry(), nil
	}

	foundActive := false
	for _, p := range state.Profiles {
		if err := ValidateWorkspaceID(p.ID); err != nil {
			return domain.WorkspaceListState{}, err
		}

		if p.ID == state.ActiveID {
			foundActive = true
		}
	}

	if !foundActive {
		state.ActiveID = state.Profiles[0].ID
	}

	return state, nil
}

// SaveRegistry atomically writes workspaces.json inside the app directory.
func SaveRegistry(state domain.WorkspaceListState) error {
	path, err := registryPath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create app directory: %w", err)
	}

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("encode workspace registry: %w", err)
	}

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("write workspace registry temp: %w", err)
	}

	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("replace workspace registry: %w", err)
	}

	return nil
}

// WorkspaceDir returns the directory holding a workspace's SQLite file and sync state.
// The default workspace lives directly in the app directory so existing data is preserved.
func WorkspaceDir(id string) (string, error) {
	if err := ValidateWorkspaceID(id); err != nil {
		return "", err
	}

	dir, err := appdir.Dir()
	if err != nil {
		return "", err
	}

	if id == domain.DefaultWorkspaceID {
		return dir, nil
	}

	return filepath.Join(dir, "workspaces", id), nil
}

// ResolveWorkspaceDBPath locates the SQLite database file for the given workspace ID.
func ResolveWorkspaceDBPath(id string) (string, error) {
	dir, err := WorkspaceDir(id)
	if err != nil {
		return "", err
	}

	if appdir.IsDev() {
		return filepath.Join(dir, "tapa_dev.sqlite"), nil
	}

	return filepath.Join(dir, "tapa.sqlite"), nil
}

// OpenWorkspaceStore opens the isolated database and scoped secret store for id.
func OpenWorkspaceStore(
	ctx context.Context,
	id string,
	baseSecrets ports.SecretStore,
) (*sqlstore.Store, ports.SecretStore, error) {
	dbPath, err := ResolveWorkspaceDBPath(id)
	if err != nil {
		return nil, nil, err
	}

	if err := os.MkdirAll(filepath.Dir(dbPath), 0o700); err != nil {
		return nil, nil, fmt.Errorf("create workspace directory: %w", err)
	}

	scoped := keyring.NewScopedStore(baseSecrets, id)
	byobsync.PersistRevisions(filepath.Join(filepath.Dir(dbPath), "byob_revision"))

	sqliteStore, err := sqlite.Open(ctx, dbPath)
	if err != nil {
		return nil, nil, err
	}

	return selectBackend(ctx, sqliteStore, scoped, postgres.Open), scoped, nil
}

// RemoveWorkspaceDir deletes the on-disk folder for a non-default workspace.
func RemoveWorkspaceDir(id string) error {
	if id == domain.DefaultWorkspaceID {
		return errors.New("cannot delete the default workspace directory")
	}

	dir, err := WorkspaceDir(id)
	if err != nil {
		return err
	}

	return os.RemoveAll(dir)
}
