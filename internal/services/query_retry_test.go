package services

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestHTTPMethod_SafeAndIdempotent(t *testing.T) {
	cases := []struct {
		method     domain.HTTPMethod
		safe       bool
		idempotent bool
	}{
		{domain.MethodGET, true, true},
		{domain.MethodHEAD, true, true},
		{domain.MethodOPTIONS, true, true},
		{domain.MethodQUERY, true, true},
		{domain.MethodPUT, false, true},
		{domain.MethodDELETE, false, true},
		{domain.MethodPOST, false, false},
		{domain.MethodPATCH, false, false},
	}

	for _, tc := range cases {
		assert.Equal(t, tc.safe, tc.method.IsSafe(), "%s.IsSafe()", tc.method)
		assert.Equal(t, tc.idempotent, tc.method.IsIdempotent(), "%s.IsIdempotent()", tc.method)
	}
}

func TestRunCollection_RetriesSafeQueryOn503Only(t *testing.T) {
	var queryHits atomic.Int32
	var postHits atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case string(domain.MethodQUERY):
			if queryHits.Add(1) == 1 {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
		case string(domain.MethodPOST):
			postHits.Add(1)
			w.WriteHeader(http.StatusServiceUnavailable)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer srv.Close()

	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "q.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })

	svc := NewSuite(store, store, store, memSecrets{}, httpx.NewExecutor(), scripting.NewGojaRunner(), testAdapters())

	_, err = svc.SaveCollection(ctx, domain.Collection{ID: "c-q", Name: "Query Retry"})
	require.NoError(t, err)

	_, err = svc.SaveRequest(ctx, domain.Request{
		ID:            "r-query",
		CollectionID:  "c-q",
		Name:          "Search",
		Method:        domain.MethodQUERY,
		URL:           srv.URL + "/search",
		BodyFormat:    domain.BodyJSON,
		Body:          `{"q":"hi"}`,
		VerifySSL:     true,
		TimeoutMs:     5000,
		AutoEncodeURL: true,
		Position:      0,
	})
	require.NoError(t, err)

	_, err = svc.SaveRequest(ctx, domain.Request{
		ID:            "r-post",
		CollectionID:  "c-q",
		Name:          "Create",
		Method:        domain.MethodPOST,
		URL:           srv.URL + "/create",
		BodyFormat:    domain.BodyJSON,
		Body:          `{"a":1}`,
		VerifySSL:     true,
		TimeoutMs:     5000,
		AutoEncodeURL: true,
		Position:      1,
	})
	require.NoError(t, err)

	report, err := svc.RunCollection(ctx, "c-q", "")
	require.NoError(t, err)
	require.Len(t, report.Items, 2)

	assert.Equal(t, http.StatusOK, report.Items[0].StatusCode)
	assert.Equal(t, int32(2), queryHits.Load())

	assert.Equal(t, http.StatusServiceUnavailable, report.Items[1].StatusCode)
	assert.Equal(t, int32(1), postHits.Load())
}
