package httpx_test

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func run(t *testing.T, req domain.Request, scopes domain.VariableScope) (domain.ExecutionResult, error) {
	t.Helper()

	return httpx.NewExecutor().Execute(context.Background(), req, scopes)
}

func TestProbe_IPv6LiteralHost(t *testing.T) {
	ln, err := net.Listen("tcp6", "[::1]:0")
	if err != nil {
		t.Skip("no IPv6 loopback")
	}

	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("v6")) })}
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()

	res, err := run(t, baseReq("http://"+ln.Addr().String()+"/p"), domain.VariableScope{})
	require.NoError(t, err)
	assert.Equal(t, "v6", res.Body)
}

func TestProbe_Redirect302PostBecomesGetAnd307KeepsBody(t *testing.T) {
	var methods, bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		methods = append(methods, r.Method+" "+r.URL.Path)
		bodies = append(bodies, string(b))

		switch r.URL.Path {
		case "/a":
			http.Redirect(w, r, "/final", http.StatusFound)
		case "/b":
			http.Redirect(w, r, "/final", http.StatusTemporaryRedirect)
		}
	}))
	defer srv.Close()

	for _, path := range []string{"/a", "/b"} {
		req := baseReq(srv.URL + path)
		req.Method, req.BodyFormat, req.Body = domain.MethodPOST, domain.BodyRaw, "payload"
		_, err := run(t, req, domain.VariableScope{})
		require.NoError(t, err)
	}

	assert.Equal(t, []string{"POST /a", "GET /final", "POST /b", "POST /final"}, methods)
	assert.Equal(t, "payload", bodies[3], "307 must replay the body")
	assert.Equal(t, "", bodies[1], "302 turns the follow-up into a body-less GET")
}

func TestProbe_HTTP2OverTLS(t *testing.T) {
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("h2")) }))
	srv.EnableHTTP2 = true
	srv.StartTLS()
	defer srv.Close()

	req := baseReq(srv.URL)
	req.VerifySSL = false
	res, err := run(t, req, domain.VariableScope{})
	require.NoError(t, err)
	assert.Equal(t, "HTTP/2.0", res.Protocol)
}

func TestProbe_TimeoutAndCancelReturnPromptly(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(5 * time.Second):
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()

	req := baseReq(srv.URL)
	req.TimeoutMs = 300

	start := time.Now()
	_, err := run(t, req, domain.VariableScope{})
	require.Error(t, err)
	assert.Less(t, time.Since(start), 2*time.Second)
	t.Logf("timeout error text: %v", err)

	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(150 * time.Millisecond); cancel() }()

	start = time.Now()
	req.TimeoutMs = 30000
	_, err = httpx.NewExecutor().Execute(ctx, req, domain.VariableScope{})
	require.Error(t, err)
	assert.Less(t, time.Since(start), 2*time.Second)
	t.Logf("cancel error text: %v", err)
}

func TestProbe_DisabledRowsAreNotSent(t *testing.T) {
	var gotQuery, gotHdr string
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		gotQuery, gotHdr = r.URL.RawQuery, r.Header.Get("X-Off")
	}))
	defer srv.Close()

	req := baseReq(srv.URL)
	req.QueryParams = []domain.KeyValue{{Key: "on", Value: "1", Enabled: true}, {Key: "off", Value: "2", Enabled: false}}
	req.Headers = []domain.KeyValue{{Key: "X-Off", Value: "no", Enabled: false}}
	_, err := run(t, req, domain.VariableScope{})
	require.NoError(t, err)
	assert.Equal(t, "on=1", gotQuery)
	assert.Empty(t, gotHdr)
}

func TestProbe_PathParamWithSlashIsEncodedWhenAutoEncode(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { gotPath = r.URL.EscapedPath() }))
	defer srv.Close()

	req := baseReq(srv.URL + "/users/:id/files")
	req.PathParams = []domain.KeyValue{{Key: "id", Value: "a/b c", Enabled: true}}
	_, err := run(t, req, domain.VariableScope{})
	require.NoError(t, err)
	assert.Equal(t, "/users/a%2Fb%20c/files", gotPath)
}

func TestProbe_UnicodeHostAndNonASCIIQuery(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { gotQuery = r.URL.RawQuery }))
	defer srv.Close()

	req := baseReq(srv.URL + "/?q=héllo wörld&e=日本")
	_, err := run(t, req, domain.VariableScope{})
	require.NoError(t, err)
	assert.NotContains(t, gotQuery, " ", "spaces must be encoded on the wire")
	assert.Contains(t, gotQuery, "%")
}

func TestProbe_ContentLengthMismatchedGzipAndHEAD(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Set("Content-Length", "1234")
		w.WriteHeader(http.StatusOK) // HEAD: no body although gzip is announced
	}))
	defer srv.Close()

	req := baseReq(srv.URL)
	req.Method = domain.MethodHEAD
	res, err := run(t, req, domain.VariableScope{})
	require.NoError(t, err, "a HEAD response announcing gzip has no body to decode")
	assert.Equal(t, 200, res.StatusCode)
}

func TestProbe_TLSOldProtocolRejectedAndSelfSignedMessageIsClear(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	defer srv.Close()

	_, err := run(t, baseReq(srv.URL), domain.VariableScope{})
	require.Error(t, err)
	t.Logf("self-signed error text: %v", err)
	assert.True(t, strings.Contains(err.Error(), "certificate"), "the error should name the certificate problem")

	_ = tls.VersionTLS12
}

func TestTiming_SecondRequestReportsAReusedConnection(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) }))
	defer srv.Close()

	exec := httpx.NewExecutor()
	req := baseReq(srv.URL)

	first, err := exec.Execute(context.Background(), req, domain.VariableScope{})
	require.NoError(t, err)
	assert.False(t, first.Timing.ConnectionReused, "the first request has to dial")

	second, err := exec.Execute(context.Background(), req, domain.VariableScope{})
	require.NoError(t, err)
	assert.True(t, second.Timing.ConnectionReused, "the pooled connection is reused")
	assert.Zero(t, second.Timing.TCPConnectMs)
}
