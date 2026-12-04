package services

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// TestSecretLifecycle_NoPlaintextAtRestOrInOutputs follows one secret from save to send to history
// and export, asserting the plaintext only ever exists in the keychain and on the wire.
func TestSecretLifecycle_NoPlaintextAtRestOrInOutputs(t *testing.T) {
	const (
		headerSecret = "HEADER-SECRET-111"
		bearerSecret = "BEARER-SECRET-222"
		varSecret    = "VAR-SECRET-333"
	)

	var gotHeader, gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("X-Custom")
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "t.sqlite")
	store, err := sqlite.Open(ctx, dbPath)
	require.NoError(t, err)
	defer store.Close()

	secrets := memSecrets{}
	svc := NewSuite(store, store, store, secrets, httpx.NewExecutor(), nil, testAdapters())

	col, err := svc.SaveCollection(ctx, domain.Collection{ID: "c1", Name: "C", Variables: []domain.KeyValue{
		{ID: "cv1", Key: "colSecret", Value: varSecret, IsSecret: true, Enabled: true},
	}})
	require.NoError(t, err)
	assert.Equal(t, domain.KeychainPlaceholder, col.Variables[0].Value)

	saved, err := svc.SaveRequest(ctx, domain.Request{
		ID: "r1", CollectionID: "c1", Name: "R", Method: domain.MethodGET, URL: srv.URL + "/x?api_key=" + varSecret,
		VerifySSL: true, TimeoutMs: 5000, AutoEncodeURL: true,
		Headers: []domain.KeyValue{
			{ID: "h1", Key: "X-Custom", Value: headerSecret, IsSecret: true, Enabled: true},
		},
		Auth: domain.AuthConfig{Type: domain.AuthBearer, BearerToken: bearerSecret},
	})
	require.NoError(t, err)

	// 1. Nothing sensitive reaches the database row the service returns or stores.
	assert.Equal(t, domain.KeychainPlaceholder, saved.Headers[0].Value)
	assert.Equal(t, domain.KeychainPlaceholder, saved.Auth.BearerToken)

	stored, err := store.ListRequests(ctx)
	require.NoError(t, err)
	storedCols, err := store.ListCollections(ctx)
	require.NoError(t, err)
	dump := strings.Builder{}
	for _, r := range stored {
		dump.WriteString(r.Headers[0].Value + r.Auth.BearerToken)
	}
	dump.WriteString(storedCols[0].Variables[0].Value)
	assert.NotContains(t, dump.String(), headerSecret)
	assert.NotContains(t, dump.String(), bearerSecret)
	assert.NotContains(t, dump.String(), varSecret)

	// 2. Sending hydrates the real values on the wire.
	snap, err := svc.GetWorkspaceSnapshot(ctx)
	require.NoError(t, err)

	var fromSnapshot domain.Request
	for _, r := range snap.Requests {
		if r.ID == "r1" {
			fromSnapshot = r
		}
	}

	res, err := svc.ExecuteRequest(ctx, fromSnapshot, "", "exec-1")
	require.NoError(t, err)
	assert.Equal(t, 200, res.StatusCode)
	assert.Equal(t, headerSecret, gotHeader)
	assert.Equal(t, "Bearer "+bearerSecret, gotAuth)

	// 3. History and exports contain no plaintext.
	hist, err := svc.ListHistory(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, hist)

	histDump := strings.Builder{}
	for _, h := range hist {
		histDump.WriteString(h.URL + h.ResolvedURL + h.RequestSnapshot)
	}
	for _, secret := range []string{headerSecret, bearerSecret, varSecret} {
		assert.NotContains(t, histDump.String(), secret, "history must not hold %s", secret)
	}

	archive, err := svc.ExportTapaArchive(ctx)
	require.NoError(t, err)
	postman, err := svc.ExportCollectionPostman(ctx, "c1")
	require.NoError(t, err)
	openapi, err := svc.ExportCollectionOpenAPI(ctx, "c1")
	require.NoError(t, err)

	for name, doc := range map[string]string{"tapa": archive, "postman": postman, "openapi": openapi} {
		for _, secret := range []string{headerSecret, bearerSecret, varSecret} {
			assert.NotContains(t, doc, secret, "%s export must not hold %s", name, secret)
		}
	}

	// 4. Deleting the request removes its keychain entries.
	before := len(secrets)
	require.NoError(t, svc.DeleteRequest(ctx, "r1"))
	assert.Less(t, len(secrets), before, "request secrets are released on delete")
}
