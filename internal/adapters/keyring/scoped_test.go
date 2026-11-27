package keyring

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

type fakeBaseStore struct {
	data    map[string]string
	degrade bool
	loadErr error
}

func (f *fakeBaseStore) GetSecret(_ context.Context, k string) (string, error) {
	v, ok := f.data[k]
	if !ok {
		return "", ports.ErrSecretNotFound
	}
	return v, nil
}
func (f *fakeBaseStore) SetSecret(_ context.Context, k, v string) error {
	f.data[k] = v
	return nil
}
func (f *fakeBaseStore) DeleteSecret(_ context.Context, k string) error {
	delete(f.data, k)
	return nil
}
func (f *fakeBaseStore) Degraded() bool   { return f.degrade }
func (f *fakeBaseStore) LoadError() error { return f.loadErr }

func TestScopedStore_IsolatesKeysAndDelegatesStatus(t *testing.T) {
	ctx := context.Background()
	wantErr := errors.New("load boom")
	base := &fakeBaseStore{data: map[string]string{}, degrade: true, loadErr: wantErr}

	// Nil, empty, and default workspace return base directly.
	assert.Nil(t, NewScopedStore(nil, "ws-1"))
	assert.Same(t, base, NewScopedStore(base, ""))
	assert.Same(t, base, NewScopedStore(base, domain.DefaultWorkspaceID))

	// Non-default workspace prefixes every key.
	scoped := NewScopedStore(base, "ws-alpha").(*ScopedStore)
	require.NoError(t, scoped.SetSecret(ctx, "api-key", "secret-123"))
	assert.Equal(t, "secret-123", base.data["ws:ws-alpha:api-key"])

	got, err := scoped.GetSecret(ctx, "api-key")
	require.NoError(t, err)
	assert.Equal(t, "secret-123", got)

	assert.True(t, scoped.Degraded())
	assert.ErrorIs(t, scoped.LoadError(), wantErr)

	require.NoError(t, scoped.DeleteSecret(ctx, "api-key"))
	_, err = scoped.GetSecret(ctx, "api-key")
	assert.ErrorIs(t, err, ports.ErrSecretNotFound)
}

func TestScopedStore_PlainBaseWithoutStatusInterfaces(t *testing.T) {
	scoped := NewScopedStore(NewStore(), "ws-plain").(*ScopedStore)
	assert.NotNil(t, scoped)
	assert.False(t, scoped.Degraded() && scoped.LoadError() == nil)
}
