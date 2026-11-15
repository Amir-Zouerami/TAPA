package httpx_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/andybalholm/brotli"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestExecutor_ExecuteWithVariablesAuthAndBrotli(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer tok-abc", r.Header.Get("Authorization"))
		assert.Equal(t, "1", r.URL.Query().Get("page"))

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Encoding", "br")
		bw := brotli.NewWriter(w)
		defer bw.Close()
		_ = json.NewEncoder(bw).Encode(map[string]any{"ok": true, "user": "amir"})
	}))
	defer srv.Close()

	exec := httpx.NewExecutor()
	res, err := exec.Execute(context.Background(), domain.Request{
		Method: domain.MethodGET,
		URL:    "{{baseUrl}}/users/:id",
		PathParams: []domain.KeyValue{
			{ID: "p1", Key: "id", Value: "42", Enabled: true},
		},
		QueryParams: []domain.KeyValue{
			{ID: "q1", Key: "page", Value: "1", Enabled: true},
		},
		Auth: domain.AuthConfig{
			Type:        domain.AuthBearer,
			BearerToken: "{{token}}",
		},
		VerifySSL: true,
	}, domain.VariableScope{
		Environment: map[string]string{
			"baseUrl": srv.URL,
			"token":   "tok-abc",
		},
	})
	require.NoError(t, err)
	assert.Equal(t, 200, res.StatusCode)
	assert.Contains(t, res.Body, `"user":"amir"`)
	assert.Equal(t, srv.URL+"/users/42?page=1", res.WireAudit.URL)
	assert.GreaterOrEqual(t, res.Timing.TotalMs, 0.0)
}

func TestExecutor_GzipAndFilterJSONAndCodegen(t *testing.T) {
	var gzBuf bytes.Buffer
	gz := gzip.NewWriter(&gzBuf)
	_, _ = gz.Write([]byte(`{"items":[{"id":1,"name":"alpha"},{"id":2,"name":"beta"}]}`))
	_ = gz.Close()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Encoding", "gzip")
		_, _ = w.Write(gzBuf.Bytes())
	}))
	defer srv.Close()

	exec := httpx.NewExecutor()
	res, err := exec.Execute(context.Background(), domain.Request{
		Method: domain.MethodGET,
		URL:    srv.URL,
	}, domain.VariableScope{})
	require.NoError(t, err)

	filtered, err := httpx.FilterJSON(res.Body, "$.items[1].name")
	require.NoError(t, err)
	assert.Equal(t, `"beta"`, filtered)

	curl, err := httpx.GenerateCodeSnippet("curl", domain.Request{
		Method:     domain.MethodPOST,
		URL:        "https://api.example.com/v1/test",
		BodyFormat: domain.BodyGraphQL,
		GraphQL: domain.GraphQLBody{
			Query:     "query { ping }",
			Variables: "{}",
		},
		Auth: domain.AuthConfig{
			Type:        domain.AuthAPIKey,
			APIKeyName:  "X-Key",
			APIKeyValue: "secret-k",
			APIKeyIn:    "header",
		},
	}, domain.VariableScope{})
	require.NoError(t, err)
	assert.Contains(t, curl, "curl -X POST")
	assert.Contains(t, curl, "X-Key: secret-k")
	assert.Contains(t, curl, `"query":"query { ping }"`)
}

func TestExecutor_DigestAuthChallengeRetry(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHdr := r.Header.Get("Authorization")
		if authHdr == "" {
			w.Header().Set("WWW-Authenticate", `Digest realm="tapa", nonce="dcd98b7102dd2f0e8b11d0f600bfb0c093", qop="auth", opaque="5ccc069c403ebaf9f0171e9517f40e41"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		assert.Contains(t, authHdr, `Digest username="alice"`)
		assert.Contains(t, authHdr, `realm="tapa"`)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"authed":true}`))
	}))
	defer srv.Close()

	exec := httpx.NewExecutor()
	res, err := exec.Execute(context.Background(), domain.Request{
		Method: domain.MethodGET,
		URL:    srv.URL + "/secure",
		Auth: domain.AuthConfig{
			Type:           domain.AuthDigest,
			DigestUsername: "alice",
			DigestPassword: "secret",
		},
	}, domain.VariableScope{})
	require.NoError(t, err)
	assert.Equal(t, 200, res.StatusCode)
	assert.Contains(t, res.Body, `"authed":true`)
}
