package httpx_test

import (
	"bytes"
	"compress/flate"
	"compress/zlib"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func deflateServer(t *testing.T, wrap func(*bytes.Buffer) interface {
	Write([]byte) (int, error)
	Close() error
}) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		var buf bytes.Buffer
		zw := wrap(&buf)
		_, _ = zw.Write([]byte(`{"ok":true}`))
		_ = zw.Close()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Encoding", "deflate")
		_, _ = w.Write(buf.Bytes())
	}))
}

func TestExecutor_DeflateZlibAndRaw(t *testing.T) {
	cases := map[string]func(*bytes.Buffer) interface {
		Write([]byte) (int, error)
		Close() error
	}{
		"zlib": func(b *bytes.Buffer) interface {
			Write([]byte) (int, error)
			Close() error
		} {
			return zlib.NewWriter(b)
		},
		"raw": func(b *bytes.Buffer) interface {
			Write([]byte) (int, error)
			Close() error
		} {
			w, _ := flate.NewWriter(b, flate.DefaultCompression)
			return w
		},
	}
	for name, wrap := range cases {
		t.Run(name, func(t *testing.T) {
			srv := deflateServer(t, wrap)
			defer srv.Close()
			res, err := httpx.NewExecutor().Execute(context.Background(), domain.Request{
				Method: domain.MethodGET, URL: srv.URL, VerifySSL: true, FollowRedirects: true,
			}, domain.VariableScope{})
			require.NoError(t, err)
			assert.JSONEq(t, `{"ok":true}`, res.Body)
		})
	}
}

func TestFilterJSON_DollarIndex(t *testing.T) {
	out, err := httpx.FilterJSON(`[{"a":1},{"a":2}]`, "$[1].a")
	require.NoError(t, err)
	assert.Equal(t, "2", out)
}

func TestGenerateCodeSnippet_GoImportsAndCSharpContentType(t *testing.T) {
	get := domain.Request{Method: domain.MethodGET, URL: "https://x.test/a", AutoEncodeURL: true}
	code, err := httpx.GenerateCodeSnippet("go", get, domain.VariableScope{})
	require.NoError(t, err)
	assert.NotContains(t, code, `"strings"`, "unused import would not compile")

	post := domain.Request{Method: domain.MethodPOST, URL: "https://x.test/a", BodyFormat: domain.BodyJSON, Body: `{"a":1}`}
	code, err = httpx.GenerateCodeSnippet("csharp", post, domain.VariableScope{})
	require.NoError(t, err)
	assert.Contains(t, code, `"application/json")`)
	assert.NotContains(t, code, `TryAddWithoutValidation("Content-Type"`)
}
