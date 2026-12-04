package services

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/importers"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
	"github.com/Amir-Zouerami/TAPA/internal/redact"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestMergePulledEnvironment_RestoresRedactedNonSecretSensitiveName(t *testing.T) {
	local := []domain.Environment{{ID: "e1", Variables: []domain.KeyValue{{Key: "api-key", Value: "local-value", Enabled: true}}}}
	remote := domain.Environment{ID: "e1", Variables: []domain.KeyValue{{Key: "api-key", Value: "***REDACTED***", Enabled: true}}}
	got := mergePulledEnvironment(local, remote)
	assert.Equal(t, "local-value", got.Variables[0].Value)
}

func TestMergePulledCollection_RestoresSharedHeaders(t *testing.T) {
	local := []domain.Collection{{ID: "c1", SharedHeaders: []domain.KeyValue{{Key: "Authorization", Value: "Bearer abc", Enabled: true}}}}
	remote := domain.Collection{ID: "c1", SharedHeaders: []domain.KeyValue{{Key: "Authorization", Value: "***REDACTED***", Enabled: true}}}
	got := mergePulledCollection(local, remote)
	assert.Equal(t, "Bearer abc", got.SharedHeaders[0].Value)
}

type memSecrets map[string]string

func (m memSecrets) GetSecret(_ context.Context, k string) (string, error) {
	if v, ok := m[k]; ok {
		return v, nil
	}
	return "", ports.ErrSecretNotFound
}

func (m memSecrets) SetSecret(_ context.Context, k, v string) error { m[k] = v; return nil }
func (m memSecrets) DeleteSecret(_ context.Context, k string) error { delete(m, k); return nil }

func TestSaveEnvironment_RenamedSecretKeepsValue(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "t.sqlite"))
	require.NoError(t, err)
	defer store.Close()
	sec := memSecrets{}
	svc := NewSuite(store, store, store, sec, nil, nil, testAdapters())

	_, err = svc.SaveEnvironment(ctx, domain.Environment{ID: "e1", Name: "E", Variables: []domain.KeyValue{
		{ID: "v1", Key: "API_KEY", Value: "s3cret", IsSecret: true, Enabled: true},
	}})
	require.NoError(t, err)

	saved, err := svc.SaveEnvironment(ctx, domain.Environment{ID: "e1", Name: "E", Variables: []domain.KeyValue{
		{ID: "v1", Key: "API_TOKEN", Value: "•••KEYCHAIN•••", IsSecret: true, Enabled: true},
	}})
	require.NoError(t, err)
	assert.Equal(t, "•••KEYCHAIN•••", saved.Variables[0].Value)
	assert.Equal(t, "s3cret", sec["env:e1:API_TOKEN"])
	_, oldExists := sec["env:e1:API_KEY"]
	assert.False(t, oldExists)
}

func TestPrepareExecution_ResolvesVaultReference(t *testing.T) {
	vault := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"data":{"password":"from-vault"},"metadata":{}}}`))
	}))
	defer vault.Close()
	t.Setenv("VAULT_ADDR", vault.URL)
	t.Setenv("VAULT_TOKEN", "tok")

	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "t.sqlite"))
	require.NoError(t, err)
	defer store.Close()
	svc := NewSuite(store, store, store, memSecrets{}, nil, nil, testAdapters())

	_, err = svc.SaveEnvironment(ctx, domain.Environment{ID: "e1", Name: "E", Variables: []domain.KeyValue{
		{ID: "v1", Key: "dbPass", Value: "vault://secret/app/db#password", Enabled: true},
	}})
	require.NoError(t, err)

	_, scopes, _, err := svc.prepareExecution(ctx, domain.Request{URL: "https://x/{{dbPass}}"}, "e1")
	require.NoError(t, err)
	assert.Equal(t, "from-vault", scopes.Environment["dbPass"])

	// A failing provider must abort instead of sending the literal reference.
	t.Setenv("VAULT_TOKEN", "")
	t.Setenv("HOME", t.TempDir())
	svc.ClearExternalSecretCache()
	_, _, _, err = svc.prepareExecution(ctx, domain.Request{URL: "https://x/{{dbPass}}"}, "e1")
	assert.ErrorContains(t, err, `variable "dbPass"`)
}

func TestPrepareExecution_UnusedBrokenReferenceDoesNotBlock(t *testing.T) {
	t.Setenv("VAULT_ADDR", "")
	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "t.sqlite"))
	require.NoError(t, err)
	defer store.Close()
	svc := NewSuite(store, store, store, memSecrets{}, nil, nil, testAdapters())
	_, err = svc.SaveEnvironment(ctx, domain.Environment{ID: "e1", Name: "E", Variables: []domain.KeyValue{
		{ID: "v1", Key: "dbPass", Value: "vault://secret/app/db#password", Enabled: true},
	}})
	require.NoError(t, err)
	_, _, _, err = svc.prepareExecution(ctx, domain.Request{URL: "https://x/none"}, "e1")
	assert.NoError(t, err)
}

func TestSaveSettings_PostgresDSNMovesToKeychain(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "t.sqlite"))
	require.NoError(t, err)
	defer store.Close()
	sec := memSecrets{}
	svc := NewSuite(store, store, store, sec, nil, nil, testAdapters())

	st := domain.DefaultSettings()
	st.PostgresDSN = "postgres://u:pw@h/db"
	saved, err := svc.SaveSettings(ctx, st)
	require.NoError(t, err)
	assert.Equal(t, domain.KeychainPlaceholder, saved.PostgresDSN)
	assert.Equal(t, "postgres://u:pw@h/db", sec[domain.PostgresDSNSecretKey])

	// Re-saving the placeholder keeps the stored secret.
	saved, err = svc.SaveSettings(ctx, saved)
	require.NoError(t, err)
	assert.Equal(t, "postgres://u:pw@h/db", sec[domain.PostgresDSNSecretKey])

	// Clearing the field removes it.
	saved.PostgresDSN = ""
	_, err = svc.SaveSettings(ctx, saved)
	require.NoError(t, err)
	_, still := sec[domain.PostgresDSNSecretKey]
	assert.False(t, still)
}

func TestExports_PostmanYAMLAndBackup(t *testing.T) {
	ctx := context.Background()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "t.sqlite"))
	require.NoError(t, err)
	defer store.Close()
	svc := NewSuite(store, store, store, memSecrets{}, nil, nil, testAdapters())

	pm, err := svc.ExportCollectionPostman(ctx, "col-starter")
	require.NoError(t, err)
	assert.Contains(t, pm, "collection/v2.1.0")
	assert.Contains(t, pm, "Echo GET Request")

	y, err := svc.ExportCollectionOpenAPIYAML(ctx, "col-starter")
	require.NoError(t, err)
	assert.Contains(t, y, "openapi: 3.1.0")

	// Round trip: our own Postman export must re-import.
	_, _, reqs, err := importers.ParsePostmanV21([]byte(pm))
	require.NoError(t, err)
	assert.NotEmpty(t, reqs)

	path, err := svc.ExportDatabaseBackup(ctx)
	require.NoError(t, err)
	copyStore, err := sqlite.Open(ctx, path)
	require.NoError(t, err)
	defer copyStore.Close()
	cols, err := copyStore.ListCollections(ctx)
	require.NoError(t, err)
	assert.NotEmpty(t, cols)
}

func TestImportTapaArchiveFile_OnlyLaunchPathsOnce(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "t.sqlite"))
	require.NoError(t, err)
	defer store.Close()
	svc := NewSuite(store, store, store, memSecrets{}, nil, nil, testAdapters())

	dir := t.TempDir()
	archive := filepath.Join(dir, "w.tapa")
	require.NoError(t, os.WriteFile(archive, []byte(`{"version":"1.0","collections":[],"folders":[],"requests":[],"environments":[]}`), 0o600))

	_, err = svc.ImportTapaArchiveFile(ctx, archive)
	assert.ErrorContains(t, err, "launch argument", "unlisted path must be refused")

	SetPendingLaunchArgs(svc, []string{archive})
	act, err := svc.ConsumePendingLaunchAction(ctx)
	require.NoError(t, err)
	assert.Equal(t, "archive", act.Kind)

	_, err = svc.ImportTapaArchiveFile(ctx, archive)
	require.NoError(t, err)
	_, err = svc.ImportTapaArchiveFile(ctx, archive)
	assert.Error(t, err, "second import of the same launch path must be refused")
}

func TestFilterResponseJSONByExecution_UsesFullBodyBeyondInlineLimit(t *testing.T) {
	// ~3 MB JSON document: larger than the 2 MB inline cap, so the inline copy is cut mid-document.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[`))
		for i := 0; i < 60000; i++ {
			if i > 0 {
				_, _ = w.Write([]byte(","))
			}
			_, _ = w.Write([]byte(`{"id":12345678,"name":"item-number-abcdefghij"}`))
		}
		_, _ = w.Write([]byte(`]}`))
	}))
	defer srv.Close()

	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "t.sqlite"))
	require.NoError(t, err)
	defer store.Close()

	exec := httpx.NewExecutor()
	svc := NewSuite(store, store, store, memSecrets{}, exec, nil, testAdapters())

	res, err := exec.Execute(ctx, domain.Request{Method: domain.MethodGET, URL: srv.URL, VerifySSL: true}, domain.VariableScope{})
	require.NoError(t, err)
	require.True(t, res.BodyTruncated)

	out, err := svc.FilterResponseJSONByExecution(res.ExecutedAt, ".items | length")
	require.NoError(t, err)
	assert.Equal(t, "60000", out)

	_, err = svc.FilterResponseJSONByExecution(res.ExecutedAt.Add(1), ".items | length")
	assert.ErrorContains(t, err, "no longer cached")
}

func TestMergeAuthSecrets_MarkerKeepsLocalButEmptyStaysCleared(t *testing.T) {
	local := domain.AuthConfig{Type: domain.AuthBearer, BearerToken: domain.KeychainPlaceholder}

	kept := mergeAuthSecrets(local, domain.AuthConfig{Type: domain.AuthBearer, BearerToken: domain.RedactedPlaceholder})
	assert.Equal(t, domain.KeychainPlaceholder, kept.BearerToken, "a redacted remote copy keeps the local secret")

	cleared := mergeAuthSecrets(local, domain.AuthConfig{Type: domain.AuthBearer, BearerToken: ""})
	assert.Empty(t, cleared.BearerToken, "a credential cleared on the other side is not resurrected")
}

func TestScrubAuthConfig_MarksOnlyCredentialsThatExist(t *testing.T) {
	out := redact.ScrubAuthConfig(domain.AuthConfig{Type: domain.AuthBasic, BasicUsername: "u", BasicPassword: "pw"})

	assert.Equal(t, "u", out.BasicUsername, "non-secret structure is kept")
	assert.Equal(t, domain.RedactedPlaceholder, out.BasicPassword)
	assert.Empty(t, out.BearerToken, "an unset credential stays empty so 'cleared' stays distinguishable")
}
