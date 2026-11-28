package workspaceinit

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

type memSecretStore struct {
	data map[string]string
}

func (m *memSecretStore) GetSecret(_ context.Context, k string) (string, error) {
	return m.data[k], nil
}
func (m *memSecretStore) SetSecret(_ context.Context, k, v string) error {
	m.data[k] = v
	return nil
}
func (m *memSecretStore) DeleteSecret(_ context.Context, k string) error {
	delete(m.data, k)
	return nil
}

func TestOpenDefaultAndWorkspaceStore(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("XDG_DATA_HOME", filepath.Join(tmp, "data"))
	t.Setenv("TAPA_DB_PATH", "")

	ctx := context.Background()
	secrets := &memSecretStore{data: map[string]string{}}

	defaultStore, err := OpenDefaultStore(ctx, secrets)
	require.NoError(t, err)
	require.NoError(t, defaultStore.Close())

	wsPath, err := ResolveWorkspaceDBPath(domain.DefaultWorkspaceID)
	require.NoError(t, err)
	assert.NotEmpty(t, wsPath)

	sidePath, err := ResolveWorkspaceDBPath("ws-side-1")
	require.NoError(t, err)
	assert.NotEqual(t, wsPath, sidePath)

	_, err = ResolveWorkspaceDBPath("../escape")
	assert.Error(t, err)

	wsStore, scoped, err := OpenWorkspaceStore(ctx, "ws-side-1", secrets)
	require.NoError(t, err)
	require.NotNil(t, scoped)
	require.NoError(t, wsStore.Close())
}
