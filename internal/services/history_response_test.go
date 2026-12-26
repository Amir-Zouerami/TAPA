package services

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestHistory_KeepsRequestAndScrubbedResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Set-Cookie", "session=abc123; Path=/")
		_, _ = w.Write([]byte(`{"hello":"world"}`))
	}))
	defer srv.Close()

	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "h.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })

	svc := NewSuite(store, store, store, memSecrets{}, httpx.NewExecutor(), scripting.NewGojaRunner(), testAdapters())

	_, err = svc.ExecuteRequest(ctx, domain.Request{
		ID: "r1", Name: "Hello", Method: domain.MethodGET, URL: srv.URL + "/hi",
		VerifySSL: true, TimeoutMs: 5000, AutoEncodeURL: true,
	}, "", "")
	require.NoError(t, err)

	list, err := svc.ListHistory(ctx)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Empty(t, list[0].RequestSnapshot)
	assert.Nil(t, list[0].Response, "lists stay light")

	full, err := svc.GetHistoryEntry(ctx, list[0].ID)
	require.NoError(t, err)
	assert.Contains(t, full.RequestSnapshot, `/hi"`)
	require.NotNil(t, full.Response)
	assert.Equal(t, 200, full.Response.StatusCode)
	assert.JSONEq(t, `{"hello":"world"}`, full.Response.Body)

	for _, c := range full.Response.Cookies {
		assert.NotContains(t, c.Value, "abc123", "cookie values are scrubbed")
	}
}
