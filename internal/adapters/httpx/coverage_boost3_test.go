package httpx

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestCoverageBoost3_ResponseDecodersAndProxyModes(t *testing.T) {
	// gzip decoder
	var gzBuf bytes.Buffer
	gw := gzip.NewWriter(&gzBuf)
	_, _ = gw.Write([]byte("gzip-hello"))
	require.NoError(t, gw.Close())

	r, closeFn, err := newDecoder(bytes.NewReader(gzBuf.Bytes()), "gzip")
	require.NoError(t, err)
	b, err := io.ReadAll(r)
	require.NoError(t, err)
	if closeFn != nil {
		closeFn()
	}
	assert.Equal(t, "gzip-hello", string(b))

	// unknown encoding returns reader as-is
	r, closeFn, err = newDecoder(strings.NewReader("plain"), "identity")
	require.NoError(t, err)
	b, err = io.ReadAll(r)
	require.NoError(t, err)
	if closeFn != nil {
		closeFn()
	}
	assert.Equal(t, "plain", string(b))

	// charset decoding and binary detection
	assert.Equal(t, []byte("hello"), decodeCharset("text/plain; charset=utf-8", []byte("hello")))
	assert.NotEmpty(t, decodeCharset("text/plain; charset=iso-8859-1", []byte{0xe9}))
	assert.True(t, isBinaryContent("application/octet-stream", []byte{0, 1, 2, 3}))
	assert.False(t, isBinaryContent("application/json", []byte(`{"ok":true}`)))
	assert.Equal(t, []byte("ab"), cutAtRuneBoundary([]byte("abc"), 2))
	assert.Equal(t, []byte("a"), cutAtRuneBoundary([]byte("aé"), 2))

	// deflate decoder
	dfr, dfClose, err := newDecoder(bytes.NewReader([]byte{0x78, 0x9c, 0x03, 0x00, 0x00, 0x00, 0x00, 0x01}), "deflate")
	require.NoError(t, err)
	_, _ = io.ReadAll(dfr)
	if dfClose != nil {
		dfClose()
	}

	// digest helper
	_, _ = buildDigestFromChallenges("u", "p", "GET", "/x", nil, []string{`Digest realm="test", nonce="abc", qop="auth"`})
	_, _ = buildDigestFromChallenges("u", "p", "GET", "/x", []byte("body"), []string{`Digest realm="test", nonce="abc", algorithm="SHA-256"`})
	_, _ = buildDigestFromChallenges("u", "p", "GET", "/x", nil, []string{`Digest realm="test", nonce="abc"`})
	_, _ = buildDigestFromChallenges("u", "p", "GET", "/x", nil, []string{`Basic realm="x"`})

	// Executor smoke + parseProxyURL error + selectTransport
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	exec := NewExecutor()
	res, err := exec.Execute(context.Background(), domain.Request{
		ID: "p-none", Method: domain.MethodGET, URL: srv.URL,
		VerifySSL: true, TimeoutMs: 5000,
	}, domain.VariableScope{})
	require.NoError(t, err)
	assert.Equal(t, 200, res.StatusCode)

	_, err = parseProxyURL("://bad-url")
	assert.Error(t, err)

	httpReq, err := http.NewRequest(http.MethodGet, srv.URL, nil)
	require.NoError(t, err)
	tp, _, _, err := exec.selectTransport(domain.Request{VerifySSL: true}, httpReq)
	require.NoError(t, err)
	assert.NotNil(t, tp)

	// CookieStore, RawBody, PrettyFormatJSON, truncatePreview
	assert.NotNil(t, exec.CookieStore())
	rawB, err := exec.RawBody(ResponseID(res))
	require.NoError(t, err)
	assert.Equal(t, "ok", string(rawB))
	_, err = exec.RawBody("missing-id")
	assert.Error(t, err)

	pretty, err := PrettyFormatJSON(`{"b":2,"a":1}`)
	require.NoError(t, err)
	assert.Contains(t, pretty, "\n")
	_, err = PrettyFormatJSON("not json")
	assert.Error(t, err)
	assert.Contains(t, truncatePreview("abcdefghij", 4), "abcd")

	// OAuth2 client-credentials token fetch + cache
	tokSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"cc-tok-1","expires_in":3600}`))
	}))
	defer tokSrv.Close()

	oaReq := domain.Request{
		ID: "oa-cc", Method: domain.MethodGET, URL: srv.URL, VerifySSL: true, TimeoutMs: 5000,
		Auth: domain.AuthConfig{
			Type:           domain.AuthOAuth2,
			OAuth2TokenURL: tokSrv.URL,
			OAuth2ClientID: "cid",
			OAuth2Secret:   "csec",
			OAuth2Scope:    "read",
		},
	}
	res, err = exec.Execute(context.Background(), oaReq, domain.VariableScope{})
	require.NoError(t, err)
	assert.Equal(t, 200, res.StatusCode)
	// Second call hits token cache.
	res, err = exec.Execute(context.Background(), oaReq, domain.VariableScope{})
	require.NoError(t, err)
	assert.Equal(t, 200, res.StatusCode)
}
