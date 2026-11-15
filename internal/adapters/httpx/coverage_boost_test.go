package httpx

import (
	"context"
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestCoverageBoost_CodegenAllTargets(t *testing.T) {
	req := domain.Request{
		Method: domain.MethodPOST,
		URL:    "https://api.example.com/items?a=1",
		Headers: []domain.KeyValue{
			{Key: "X-Custom", Value: "val", Enabled: true},
		},
		Cookies: []domain.KeyValue{
			{Key: "sid", Value: "abc", Enabled: true},
		},
		Auth: domain.AuthConfig{
			Type:        domain.AuthBearer,
			BearerToken: "tok-123",
		},
		BodyFormat: domain.BodyJSON,
		Body:       `{"hello":"world"}`,
	}

	for _, target := range []string{"curl", "fetch", "axios", "go", "csharp", "python", "rust"} {
		out, err := GenerateCodeSnippet(target, req, domain.VariableScope{})
		require.NoError(t, err, "target %s", target)
		assert.NotEmpty(t, out)
		assert.Contains(t, out, "https://api.example.com/items")
	}

	_, err := GenerateCodeSnippet("unknown", req, domain.VariableScope{})
	assert.Error(t, err)

	// Cover auth variants and multipart/binary placeholders in codegen.
	for _, auth := range []domain.AuthConfig{
		{Type: domain.AuthBasic, BasicUsername: "u", BasicPassword: "p"},
		{Type: domain.AuthAPIKey, APIKeyName: "X-Key", APIKeyValue: "k", APIKeyIn: "header"},
		{Type: domain.AuthAPIKey, APIKeyName: "api_key", APIKeyValue: "k", APIKeyIn: "query"},
		{Type: domain.AuthOAuth2, OAuth2Token: "oa"},
		{Type: domain.AuthDigest, DigestUsername: "d", DigestPassword: "p"},
		{Type: domain.AuthAWSSigV4, AWSAccessKey: "a", AWSSecretKey: "s"},
	} {
		r := req
		r.Auth = auth
		out, err := GenerateCodeSnippet("curl", r, domain.VariableScope{})
		require.NoError(t, err)
		assert.NotEmpty(t, out)
	}

	mpReq := req
	mpReq.BodyFormat = domain.BodyFormData
	mpReq.FormData = []domain.MultipartField{
		{Key: "name", Value: "tapa", FieldType: "text", Enabled: true},
		{Key: "file", FilePath: "/tmp/example.txt", FieldType: "file", Enabled: true},
	}
	out, err := GenerateCodeSnippet("fetch", mpReq, domain.VariableScope{})
	require.NoError(t, err)
	assert.NotEmpty(t, out)

	binReq := req
	binReq.BodyFormat = domain.BodyBinary
	binReq.BinaryFilePath = "/tmp/blob.bin"
	out, err = GenerateCodeSnippet("python", binReq, domain.VariableScope{})
	require.NoError(t, err)
	assert.NotEmpty(t, out)
}

func TestCoverageBoost_AuthMultipartBinaryAndHelpers(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"auth":"` + r.Header.Get("Authorization") + `"}`))
	}))
	defer srv.Close()

	exec := NewExecutor()
	ctx := context.Background()

	// Basic auth
	res, err := exec.Execute(ctx, domain.Request{
		ID: "b1", Method: domain.MethodGET, URL: srv.URL, VerifySSL: true, TimeoutMs: 5000,
		Auth: domain.AuthConfig{Type: domain.AuthBasic, BasicUsername: "alice", BasicPassword: "pw"},
	}, domain.VariableScope{})
	require.NoError(t, err)
	assert.Contains(t, res.Body, "Basic ")

	// OAuth2 bearer
	res, err = exec.Execute(ctx, domain.Request{
		ID: "o1", Method: domain.MethodGET, URL: srv.URL, VerifySSL: true, TimeoutMs: 5000,
		Auth: domain.AuthConfig{Type: domain.AuthOAuth2, OAuth2Token: "oauth-tok"},
	}, domain.VariableScope{})
	require.NoError(t, err)
	assert.Contains(t, res.Body, "Bearer oauth-tok")

	// API key in query
	res, err = exec.Execute(ctx, domain.Request{
		ID: "a1", Method: domain.MethodGET, URL: srv.URL + "?x=1", VerifySSL: true, TimeoutMs: 5000,
		Auth: domain.AuthConfig{Type: domain.AuthAPIKey, APIKeyName: "key", APIKeyValue: "secret", APIKeyIn: "query"},
	}, domain.VariableScope{})
	require.NoError(t, err)
	assert.Equal(t, 200, res.StatusCode)

	// Multipart form-data with text + real temp file
	tmpFile := filepath.Join(t.TempDir(), "upload.txt")
	require.NoError(t, os.WriteFile(tmpFile, []byte("file-content"), 0o600))

	res, err = exec.Execute(ctx, domain.Request{
		ID: "m1", Method: domain.MethodPOST, URL: srv.URL, VerifySSL: true, TimeoutMs: 5000,
		BodyFormat: domain.BodyFormData,
		FormData: []domain.MultipartField{
			{Key: "field", Value: "val", FieldType: "text", Enabled: true},
			{Key: "file", FilePath: tmpFile, FieldType: "file", ContentType: "text/plain", Enabled: true},
		},
	}, domain.VariableScope{})
	require.NoError(t, err)
	assert.Equal(t, 200, res.StatusCode)

	// Binary body with real temp file
	res, err = exec.Execute(ctx, domain.Request{
		ID: "bin1", Method: domain.MethodPOST, URL: srv.URL, VerifySSL: true, TimeoutMs: 5000,
		BodyFormat:     domain.BodyBinary,
		BinaryFilePath: tmpFile,
	}, domain.VariableScope{})
	require.NoError(t, err)
	assert.Equal(t, 200, res.StatusCode)

	// Helpers
	assert.Equal(t, "http://***@example.com/a", redactURLForError("http://user:secret@example.com/a"))
	assert.Equal(t, "not-a-url", redactURLForError("not-a-url"))

	assert.Contains(t, setQueryParam("https://example.com?a=1", "b", "2"), "b=2")

	// Certificate error wording
	assert.Contains(t, certificateProblem(x509.UnknownAuthorityError{}), "unknown authority")
	assert.Contains(t, certificateProblem(x509.HostnameError{Host: "bad.test", Certificate: &x509.Certificate{}}), "bad.test")
	assert.Contains(t, certificateProblem(x509.CertificateInvalidError{Reason: x509.Expired}), "expired")

	// HTTP/3 transport constructor & SystemProxy smoke
	h3, err := newHTTP3Transport(domain.Request{VerifySSL: true})
	require.NoError(t, err)
	h3.CloseIdleConnections()
	dummyReq, err := http.NewRequest(http.MethodGet, "https://example.com", nil)
	require.NoError(t, err)
	_, _ = SystemProxy(dummyReq)
}
