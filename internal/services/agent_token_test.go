package services

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestAgentHTTPToken_SettingsKeepOnlyAPlaceholderButTheUICanReadTheTokenBack(t *testing.T) {
	ctx := context.Background()

	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "token.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })

	svc := NewSuite(store, store, store, memSecrets{}, nil, nil, testAdapters())

	cfg := domain.DefaultSettings()
	cfg.Agent.HTTPEnabled = true
	cfg.Agent.HTTPToken = "s3cret-token"

	saved, err := svc.SaveSettings(ctx, cfg)
	require.NoError(t, err)
	assert.Equal(t, domain.KeychainPlaceholder, saved.Agent.HTTPToken, "the settings never hold the token")

	loaded, err := svc.GetSettings(ctx)
	require.NoError(t, err)
	assert.Equal(t, domain.KeychainPlaceholder, loaded.Agent.HTTPToken)

	token, err := svc.RevealAgentHTTPToken(ctx)
	require.NoError(t, err)
	assert.Equal(t, "s3cret-token", token)
	assert.Equal(t, "s3cret-token", ResolveAgentHTTPToken(ctx, svc), "the host process reads the same token")
}
