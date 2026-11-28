package workspaceinit

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/keyring"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestValidateWorkspaceID(t *testing.T) {
	assert.NoError(t, ValidateWorkspaceID("default"))
	assert.NoError(t, ValidateWorkspaceID("ws-abc123_4"))
	assert.Error(t, ValidateWorkspaceID(""))
	assert.Error(t, ValidateWorkspaceID("../escape"))
	assert.Error(t, ValidateWorkspaceID("a/b"))
}

func TestScopedSecretStoreIsolatesNonDefaultWorkspaces(t *testing.T) {
	ctx := context.Background()
	dir := filepath.Join(t.TempDir(), "secrets")
	base := keyring.NewStoreAt(dir)

	defaultStore := keyring.NewScopedStore(base, domain.DefaultWorkspaceID)
	wsA := keyring.NewScopedStore(base, "ws-alpha")
	wsB := keyring.NewScopedStore(base, "ws-beta")

	require.NoError(t, defaultStore.SetSecret(ctx, "env:1:TOKEN", "tok-default"))
	require.NoError(t, wsA.SetSecret(ctx, "env:1:TOKEN", "tok-alpha"))
	require.NoError(t, wsB.SetSecret(ctx, "env:1:TOKEN", "tok-beta"))

	vDef, err := defaultStore.GetSecret(ctx, "env:1:TOKEN")
	require.NoError(t, err)
	assert.Equal(t, "tok-default", vDef)

	vA, err := wsA.GetSecret(ctx, "env:1:TOKEN")
	require.NoError(t, err)
	assert.Equal(t, "tok-alpha", vA)

	vB, err := wsB.GetSecret(ctx, "env:1:TOKEN")
	require.NoError(t, err)
	assert.Equal(t, "tok-beta", vB)
}

func TestLoadSaveRegistryAndRemoveWorkspaceDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))

	// Missing file returns default single-workspace registry.
	reg, err := LoadRegistry()
	require.NoError(t, err)
	assert.Equal(t, domain.DefaultWorkspaceID, reg.ActiveID)
	require.Len(t, reg.Profiles, 1)

	// Save custom registry with unknown ActiveID falls back to first profile on load.
	reg.Profiles = append(reg.Profiles, domain.WorkspaceProfile{ID: "ws-two", Name: "Two"})
	reg.ActiveID = "missing"
	require.NoError(t, SaveRegistry(reg))

	loaded, err := LoadRegistry()
	require.NoError(t, err)
	assert.Len(t, loaded.Profiles, 2)
	assert.Equal(t, domain.DefaultWorkspaceID, loaded.ActiveID)

	// Removing default workspace is refused; invalid ID is refused; valid non-default succeeds.
	assert.Error(t, RemoveWorkspaceDir(domain.DefaultWorkspaceID))
	assert.Error(t, RemoveWorkspaceDir("../bad"))
	assert.NoError(t, RemoveWorkspaceDir("ws-two"))
}
