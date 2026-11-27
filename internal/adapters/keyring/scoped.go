package keyring

import (
	"context"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

// ScopedStore namespaces all secret keys for a non-default workspace so two
// workspaces never read or overwrite each other's keychain entries.
type ScopedStore struct {
	base   ports.SecretStore
	prefix string
}

// NewScopedStore wraps base with a workspace-specific key prefix. For the
// default workspace (or empty id) it returns base directly so existing keys
// remain unchanged and readable.
func NewScopedStore(base ports.SecretStore, workspaceID string) ports.SecretStore {
	if base == nil || workspaceID == "" || workspaceID == domain.DefaultWorkspaceID {
		return base
	}

	return &ScopedStore{
		base:   base,
		prefix: "ws:" + workspaceID + ":",
	}
}

func (s *ScopedStore) GetSecret(ctx context.Context, key string) (string, error) {
	return s.base.GetSecret(ctx, s.prefix+key)
}

func (s *ScopedStore) SetSecret(ctx context.Context, key string, value string) error {
	return s.base.SetSecret(ctx, s.prefix+key, value)
}

func (s *ScopedStore) DeleteSecret(ctx context.Context, key string) error {
	return s.base.DeleteSecret(ctx, s.prefix+key)
}

// Degraded delegates fallback status checks when the wrapped store supports it.
func (s *ScopedStore) Degraded() bool {
	if d, ok := s.base.(interface{ Degraded() bool }); ok {
		return d.Degraded()
	}

	return false
}

// LoadError delegates fallback read errors when the wrapped store supports it.
func (s *ScopedStore) LoadError() error {
	if d, ok := s.base.(interface{ LoadError() error }); ok {
		return d.LoadError()
	}

	return nil
}
