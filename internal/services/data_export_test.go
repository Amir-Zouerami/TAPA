package services

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func dataSuite(t *testing.T, sec memSecrets) (*Suite, *fakeSaver) {
	t.Helper()

	store, err := sqlite.Open(context.Background(), filepath.Join(t.TempDir(), "t.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })

	svc := NewSuite(store, store, store, sec, nil, nil, testAdapters())
	saver := &fakeSaver{path: "/chosen/tapa-secrets.json"}
	AttachFileSaver(svc, saver)

	return svc, saver
}

type secretsFile struct {
	Warning string `json:"warning"`
	Secrets []struct {
		In      string `json:"in"`
		What    string `json:"what"`
		Value   string `json:"value"`
		Problem string `json:"problem"`
	} `json:"secrets"`
}

func TestExportSecretsWritesEveryKeychainSecretWithItsPlace(t *testing.T) {
	ctx := context.Background()
	svc, saver := dataSuite(t, memSecrets{})

	_, err := svc.SaveEnvironment(ctx, domain.Environment{ID: "e1", Name: "Staging", Variables: []domain.KeyValue{
		{ID: "k1", Key: "apiKey", Value: "env-secret-1", Enabled: true, IsSecret: true},
		{ID: "k2", Key: "host", Value: "https://staging.example.com", Enabled: true},
	}})
	require.NoError(t, err)

	_, err = svc.SaveCollection(ctx, domain.Collection{ID: "c1", Name: "Payments", Variables: []domain.KeyValue{
		{ID: "k3", Key: "token", Value: "col-secret-2", Enabled: true, IsSecret: true},
	}})
	require.NoError(t, err)

	_, err = svc.SaveRequest(ctx, domain.Request{
		ID: "r1", CollectionID: "c1", Name: "Charge", Method: domain.MethodPOST, URL: "https://x",
		Auth: domain.AuthConfig{Type: domain.AuthBearer, BearerToken: "req-secret-3"},
	})
	require.NoError(t, err)

	out, err := svc.ExportSecretsToFile(ctx)
	require.NoError(t, err)
	assert.Equal(t, "/chosen/tapa-secrets.json", out.Path)
	assert.Equal(t, 3, out.Count)
	assert.Zero(t, out.Missing)

	var file secretsFile
	require.NoError(t, json.Unmarshal(saver.data, &file))
	assert.Contains(t, file.Warning, "plain text")

	found := map[string]string{}
	for _, s := range file.Secrets {
		found[s.In+" / "+s.What] = s.Value
	}

	assert.Equal(t, "env-secret-1", found[`Environment "Staging" / variable "apiKey"`])
	assert.Equal(t, "col-secret-2", found[`Collection "Payments" / variables "token"`])

	var sawBearer bool
	for _, s := range file.Secrets {
		if s.In == `Request "Charge"` && s.Value == "req-secret-3" {
			sawBearer = true
		}
	}

	assert.True(t, sawBearer, "a request's own sign-in secret is included")
	assert.NotContains(t, string(saver.data), "https://staging.example.com", "plain values are not secrets and are not listed")
}

func TestExportSecretsReportsAMissingKeychainEntryInsteadOfFailing(t *testing.T) {
	ctx := context.Background()
	sec := memSecrets{}
	svc, saver := dataSuite(t, sec)

	_, err := svc.SaveEnvironment(ctx, domain.Environment{ID: "e1", Name: "E", Variables: []domain.KeyValue{
		{ID: "k1", Key: "gone", Value: "v", Enabled: true, IsSecret: true},
		{ID: "k2", Key: "kept", Value: "w", Enabled: true, IsSecret: true},
	}})
	require.NoError(t, err)

	delete(sec, envSecretKey("e1", "gone"))

	out, err := svc.ExportSecretsToFile(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, out.Count)
	assert.Equal(t, 1, out.Missing)
	assert.Contains(t, string(saver.data), "missing from the keychain")
}

func TestExportSecretsDoesNothingWhenTheUserCancels(t *testing.T) {
	svc, saver := dataSuite(t, memSecrets{})
	saver.path = ""

	out, err := svc.ExportSecretsToFile(context.Background())
	require.NoError(t, err)
	assert.Empty(t, out.Path)
}

type fakePicker struct {
	path string
	err  error
}

func (f fakePicker) PickFile(context.Context, string, []string) (string, error) { return f.path, f.err }

func TestRestoreDatabaseBackupStagesTheChosenFile(t *testing.T) {
	ctx := context.Background()
	svc, _ := dataSuite(t, memSecrets{})

	// A real backup made from another database.
	srcStore, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "src.sqlite"))
	require.NoError(t, err)

	backup := filepath.Join(t.TempDir(), "b.sqlite")
	require.NoError(t, srcStore.BackupTo(ctx, backup))
	require.NoError(t, srcStore.Close())

	AttachFilePicker(svc, fakePicker{path: backup})

	out, err := svc.RestoreDatabaseBackup(ctx)
	require.NoError(t, err)
	assert.True(t, out.Staged)
	assert.Equal(t, backup, out.File)
}

func TestRestoreDatabaseBackupCancelAndBadFile(t *testing.T) {
	ctx := context.Background()
	svc, _ := dataSuite(t, memSecrets{})

	AttachFilePicker(svc, fakePicker{path: ""})
	out, err := svc.RestoreDatabaseBackup(ctx)
	require.NoError(t, err)
	assert.False(t, out.Staged)

	AttachFilePicker(svc, fakePicker{path: filepath.Join(t.TempDir(), "nope.sqlite")})
	_, err = svc.RestoreDatabaseBackup(ctx)
	assert.ErrorContains(t, err, "not a TAPA backup")
}

func TestExportSecretsIncludesSyncStorageAndSchematicaSecrets(t *testing.T) {
	ctx := context.Background()
	sec := memSecrets{
		byobTokenKey:                 "byob-token-1",
		byobPassphraseKey:            "pass-2",
		domain.PostgresDSNSecretKey:  "postgres://u:p@h/db",
		schematicaTokenKey("inst-1"): "sch-token-3",
	}
	svc, saver := dataSuite(t, sec)

	_, err := svc.ws(ctx).SaveSchematicaInstance(ctx, domain.SchematicaInstance{ID: "inst-1", Name: "Team", BaseURL: "https://schematica.example.com", AuthType: "token"})
	require.NoError(t, err)

	out, err := svc.ExportSecretsToFile(ctx)
	require.NoError(t, err)
	assert.Equal(t, 4, out.Count)

	body := string(saver.data)
	assert.Contains(t, body, "byob-token-1")
	assert.Contains(t, body, "pass-2")
	assert.Contains(t, body, "postgres://u:p@h/db")
	assert.Contains(t, body, "sch-token-3")
	assert.Contains(t, body, `Schematica server \"Team\"`)
}
