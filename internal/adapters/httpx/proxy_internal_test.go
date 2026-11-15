package httpx

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func resetSystemProxy(t *testing.T) {
	t.Helper()
	for _, name := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy", "ALL_PROXY", "all_proxy", "NO_PROXY", "no_proxy"} {
		t.Setenv(name, "")
	}
	systemProxy = &cachedProxy{ttl: time.Nanosecond}
	t.Cleanup(func() { systemProxy = &cachedProxy{ttl: systemProxyTTL} })
}

func proxyFor1(t *testing.T, req domain.Request, target string) string {
	t.Helper()
	fn, err := proxyFor(req)
	require.NoError(t, err)
	if fn == nil {
		return ""
	}
	u, err := url.Parse(target)
	require.NoError(t, err)
	got, err := fn(u)
	require.NoError(t, err)
	if got == nil {
		return ""
	}

	return got.String()
}

func TestProxy_SystemFollowsEnvironment(t *testing.T) {
	resetSystemProxy(t)
	assert.Equal(t, "", proxyFor1(t, domain.Request{}, "http://api.example.test/x"), "no proxy configured")

	t.Setenv("HTTP_PROXY", "http://127.0.0.1:3128")
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:3129")
	t.Setenv("NO_PROXY", "internal.test")
	assert.Equal(t, "http://127.0.0.1:3128", proxyFor1(t, domain.Request{}, "http://api.example.test/x"))
	assert.Equal(t, "http://127.0.0.1:3129", proxyFor1(t, domain.Request{}, "https://api.example.test/x"))
	assert.Equal(t, "", proxyFor1(t, domain.Request{}, "http://internal.test/x"), "NO_PROXY is honoured")
}

func TestProxy_AllProxyIsAFallback(t *testing.T) {
	resetSystemProxy(t)
	t.Setenv("ALL_PROXY", "http://127.0.0.1:1080")
	assert.Equal(t, "http://127.0.0.1:1080", proxyFor1(t, domain.Request{}, "https://api.example.test/x"))
}

func TestProxy_OffIgnoresSystem(t *testing.T) {
	resetSystemProxy(t)
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:3128")
	assert.Equal(t, "", proxyFor1(t, domain.Request{ProxyOff: true}, "http://api.example.test/x"))
}

func TestProxy_CustomWithBypass(t *testing.T) {
	resetSystemProxy(t)
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:1111")
	req := domain.Request{ProxyURL: "http://127.0.0.1:8888", ProxyBypass: "*.corp.test, 10.0.0.0/8"}
	assert.Equal(t, "http://127.0.0.1:8888", proxyFor1(t, req, "http://api.example.test/x"))
	assert.Equal(t, "", proxyFor1(t, req, "http://svc.corp.test/x"))
	assert.Equal(t, "", proxyFor1(t, req, "http://10.1.2.3/x"))
}

func TestProxy_RequestURLWinsOverOff(t *testing.T) {
	resetSystemProxy(t)
	req := domain.Request{ProxyURL: "http://127.0.0.1:9999", ProxyOff: true}
	assert.Equal(t, "http://127.0.0.1:9999", proxyFor1(t, req, "http://api.example.test/x"))
	// An explicit per-request proxy is used even for loopback targets (for debugging proxies).
	assert.Equal(t, "http://127.0.0.1:9999", proxyFor1(t, req, "http://localhost:3000/x"))
}

func TestProxy_InvalidURLIsAnError(t *testing.T) {
	_, err := proxyFor(domain.Request{ProxyURL: "ftp://host:1"})
	require.Error(t, err)
}

func TestProxy_EndToEndReportsProxyUsed(t *testing.T) {
	resetSystemProxy(t)
	var hits atomic.Int32
	var seenURL atomic.Value
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		seenURL.Store(r.URL.String())
		_, _ = w.Write([]byte("via proxy"))
	}))
	defer proxy.Close()

	run := func(req domain.Request) domain.ExecutionResult {
		req.Method = domain.MethodGET
		req.URL = "http://api.example.test/hello"
		req.TimeoutMs = 5000
		res, err := NewExecutor().Execute(context.Background(), req, domain.VariableScope{})
		require.NoError(t, err)

		return res
	}

	res := run(domain.Request{ProxyURL: proxy.URL})
	assert.Equal(t, "via proxy", res.Body)
	assert.Equal(t, proxy.URL, res.ProxyUsed)
	assert.Equal(t, "http://api.example.test/hello", seenURL.Load())
	assert.EqualValues(t, 1, hits.Load())

	t.Setenv("HTTP_PROXY", proxy.URL)
	res = run(domain.Request{})
	assert.Equal(t, proxy.URL, res.ProxyUsed, "system mode picks up the environment proxy")
	assert.EqualValues(t, 2, hits.Load())
}

func TestProxy_UsedHidesCredentials(t *testing.T) {
	resetSystemProxy(t)
	u, _ := url.Parse("http://api.example.test/x")
	got := proxyUsedFor(domain.Request{ProxyURL: "http://bob:secret@127.0.0.1:8080"}, u)
	assert.Equal(t, "http://bob:xxxxx@127.0.0.1:8080", got)
}

func TestParseWindowsProxy(t *testing.T) {
	assert.Nil(t, parseWindowsProxy(false, "p:1", ""))

	got := parseWindowsProxy(true, "proxy.corp:8080", "*.corp.test;<local>")
	require.NotNil(t, got)
	assert.Equal(t, "proxy.corp:8080", got.config.HTTPProxy)
	assert.Equal(t, "proxy.corp:8080", got.config.HTTPSProxy)
	assert.Equal(t, "*.corp.test", got.config.NoProxy)
	assert.True(t, got.bypassPlainHosts, "<local> means plain host names skip the proxy")

	got = parseWindowsProxy(true, "http=a:1;https=b:2;ftp=c:3", "")
	assert.Equal(t, "a:1", got.config.HTTPProxy)
	assert.Equal(t, "b:2", got.config.HTTPSProxy)
	assert.False(t, got.bypassPlainHosts)
}

func TestOSProxy_LocalBypassSkipsPlainHostNamesOnly(t *testing.T) {
	fn := parseWindowsProxy(true, "proxy.corp:8080", "<local>").proxyFunc()
	via := func(target string) string {
		u, _ := url.Parse(target)
		got, err := fn(u)
		require.NoError(t, err)
		if got == nil {
			return ""
		}

		return got.Host
	}

	assert.Equal(t, "", via("http://intranet:8080/x"), "a dotless name goes direct")
	assert.Equal(t, "proxy.corp:8080", via("http://api.example.test/x"), "a dotted name uses the proxy")
	assert.Equal(t, "proxy.corp:8080", via("http://10.1.2.3/x"), "an IP address is not a plain name")

	// Without <local> a plain name is proxied like any other.
	plain := parseWindowsProxy(true, "proxy.corp:8080", "").proxyFunc()
	u, _ := url.Parse("http://intranet/x")
	got, _ := plain(u)
	require.NotNil(t, got)
}

func TestParseScutilProxy(t *testing.T) {
	out := `<dictionary> {
  ExceptionsList : <array> {
    0 : *.local
    1 : 169.254/16
  }
  HTTPEnable : 1
  HTTPPort : 8080
  HTTPProxy : 127.0.0.1
  HTTPSEnable : 0
}`
	cfg := parseScutilProxy(out)
	require.NotNil(t, cfg)
	assert.Equal(t, "127.0.0.1:8080", cfg.HTTPProxy)
	assert.Equal(t, "", cfg.HTTPSProxy)
	assert.Equal(t, "*.local,169.254/16", cfg.NoProxy)
	assert.Nil(t, parseScutilProxy("<dictionary> {\n  HTTPEnable : 0\n}"))
}

func TestProxy_PooledTransportFollowsSystemProxyChanges(t *testing.T) {
	resetSystemProxy(t)

	tr, err := newTransport(domain.Request{})
	require.NoError(t, err)
	require.NotNil(t, tr.Proxy)

	target, _ := url.Parse("http://api.example.test/x")
	got, err := tr.Proxy(&http.Request{URL: target})
	require.NoError(t, err)
	assert.Nil(t, got)

	t.Setenv("HTTP_PROXY", "http://127.0.0.1:3128")
	got, err = tr.Proxy(&http.Request{URL: target})
	require.NoError(t, err)
	require.NotNil(t, got, "an existing transport must pick up the new system proxy")
	assert.Equal(t, "127.0.0.1:3128", got.Host)
}
