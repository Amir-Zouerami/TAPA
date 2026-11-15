package httpx_test

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func baseReq(u string) domain.Request {
	return domain.Request{
		Method: domain.MethodGET, URL: u,
		VerifySSL: true, FollowRedirects: true, AutoEncodeURL: true, TimeoutMs: 5000,
	}
}

func TestExecute_QueryKeepsDeclarationOrderAndEncodesSpacesAsPercent20(t *testing.T) {
	var gotRaw string
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { gotRaw = r.URL.RawQuery }))
	defer srv.Close()

	req := baseReq(srv.URL + "/?z=1&sig=a%2Bb")
	req.QueryParams = []domain.KeyValue{
		{Key: "b", Value: "x y", Enabled: true},
		{Key: "a", Value: "2", Enabled: true},
	}

	_, err := httpx.NewExecutor().Execute(context.Background(), req, domain.VariableScope{})
	require.NoError(t, err)
	assert.Equal(t, "z=1&sig=a%2Bb&b=x%20y&a=2", gotRaw)
}

func TestExecute_NoAutoEncodeStillEscapesIllegalBytes(t *testing.T) {
	var gotRaw string
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { gotRaw = r.URL.RawQuery }))
	defer srv.Close()

	req := baseReq(srv.URL)
	req.AutoEncodeURL = false
	req.QueryParams = []domain.KeyValue{{Key: "q", Value: "x y é", Enabled: true}}

	res, err := httpx.NewExecutor().Execute(context.Background(), req, domain.VariableScope{})
	require.NoError(t, err)
	assert.Equal(t, 200, res.StatusCode)
	assert.Equal(t, "q=x%20y%20%C3%A9", gotRaw)
}

func TestExecute_SchemeLessLoopbackUsesHTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) }))
	defer srv.Close()

	res, err := httpx.NewExecutor().Execute(context.Background(),
		baseReq(strings.TrimPrefix(srv.URL, "http://")+"/p"), domain.VariableScope{})
	require.NoError(t, err)
	assert.Equal(t, "ok", res.Body)
	assert.True(t, strings.HasPrefix(res.WireAudit.URL, "http://"))
}

func TestExecute_SendsDefaultUserAgentAndOrderedFormBody(t *testing.T) {
	var ua, body string
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		ua = r.Header.Get("User-Agent")
		var b bytes.Buffer
		_, _ = b.ReadFrom(r.Body)
		body = b.String()
	}))
	defer srv.Close()

	req := baseReq(srv.URL)
	req.Method = domain.MethodPOST
	req.BodyFormat = domain.BodyURLEncoded
	req.FormData = []domain.MultipartField{
		{Key: "b", Value: "1", Enabled: true},
		{Key: "a", Value: "2", Enabled: true},
	}

	res, err := httpx.NewExecutor().Execute(context.Background(), req, domain.VariableScope{})
	require.NoError(t, err)
	assert.Equal(t, "b=1&a=2", body)
	assert.True(t, strings.HasPrefix(ua, "TAPA/"))

	// The wire audit reflects what really went out, including transport-added headers.
	var sawHost bool
	for _, h := range res.WireAudit.Headers {
		if h.Key == "User-Agent" {
			assert.Equal(t, ua, h.Value)
		}
		sawHost = sawHost || h.Key == "Host"
	}
	assert.True(t, sawHost)
}

func TestExecute_CrossOriginRedirectStripsCredentialHeaders(t *testing.T) {
	var gotSecret, gotKey, gotAccept string
	other := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		gotSecret = r.Header.Get("X-Secret-Token")
		gotKey = r.Header.Get("X-Custom-Name")
		gotAccept = r.Header.Get("Accept")
	}))
	defer other.Close()

	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 127.0.0.1 vs localhost differ as hosts, so this is a cross-origin hop.
		http.Redirect(w, r, strings.Replace(other.URL, "127.0.0.1", "localhost", 1), http.StatusTemporaryRedirect)
	}))
	defer origin.Close()

	req := baseReq(origin.URL)
	req.Headers = []domain.KeyValue{
		{Key: "X-Secret-Token", Value: "s3", Enabled: true},
		{Key: "X-Custom-Name", Value: "k", Enabled: true},
		{Key: "Accept", Value: "application/json", Enabled: true},
	}
	req.Auth = domain.AuthConfig{Type: domain.AuthAPIKey, APIKeyName: "X-Custom-Name", APIKeyValue: "k", APIKeyIn: "header"}

	res, err := httpx.NewExecutor().Execute(context.Background(), req, domain.VariableScope{})
	require.NoError(t, err)
	assert.Len(t, res.RedirectHops, 1)
	assert.Empty(t, gotSecret, "sensitive-named header must not follow a cross-origin redirect")
	assert.Empty(t, gotKey, "configured API-key header must not follow a cross-origin redirect")
	assert.Equal(t, "application/json", gotAccept)
}

func TestExecute_RedirectLimitKeepsLastResponseAndHops(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, srv.URL+"/again", http.StatusFound)
	}))
	defer srv.Close()

	req := baseReq(srv.URL)
	req.MaxRedirects = 2

	res, err := httpx.NewExecutor().Execute(context.Background(), req, domain.VariableScope{})
	require.NoError(t, err)
	assert.Equal(t, http.StatusFound, res.StatusCode)
	assert.Len(t, res.RedirectHops, 2)
}

func TestExecute_ExplicitCookieWinsOverJarCookie(t *testing.T) {
	var cookieHeaders []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/set" {
			http.SetCookie(w, &http.Cookie{Name: "sid", Value: "jar", Path: "/"})
			return
		}
		cookieHeaders = r.Header.Values("Cookie")
	}))
	defer srv.Close()

	exec := httpx.NewExecutor()
	_, err := exec.Execute(context.Background(), baseReq(srv.URL+"/set"), domain.VariableScope{})
	require.NoError(t, err)

	req := baseReq(srv.URL + "/use")
	req.Cookies = []domain.KeyValue{{Key: "sid", Value: "explicit", Enabled: true}}
	_, err = exec.Execute(context.Background(), req, domain.VariableScope{})
	require.NoError(t, err)

	require.Len(t, cookieHeaders, 1)
	assert.Equal(t, "sid=explicit", cookieHeaders[0])
}

func TestExecute_StreamingTimeoutKeepsPartialBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: one\n\n"))
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()

	req := baseReq(srv.URL)
	req.TimeoutMs = 300

	res, err := httpx.NewExecutor().Execute(context.Background(), req, domain.VariableScope{})
	require.NoError(t, err)
	assert.Contains(t, res.Body, "data: one")
	assert.True(t, res.BodyTruncated)

	var flagged bool
	for _, h := range res.Headers {
		flagged = flagged || h.Key == "X-Tapa-Partial-Body"
	}
	assert.True(t, flagged)
}

func TestExecute_TruncatedBodyIsCachedForServerSideFilter(t *testing.T) {
	var sb strings.Builder
	sb.WriteString(`{"items":[`)
	for i := 0; i < 400000; i++ {
		if i > 0 {
			sb.WriteString(",")
		}
		fmt.Fprintf(&sb, `{"n":%d}`, i)
	}
	sb.WriteString(`],"id":9007199254740993}`)
	big := sb.String()
	require.Greater(t, len(big), 2*1024*1024)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(big))
	}))
	defer srv.Close()

	exec := httpx.NewExecutor()
	res, err := exec.Execute(context.Background(), baseReq(srv.URL), domain.VariableScope{})
	require.NoError(t, err)
	require.True(t, res.BodyTruncated)
	assert.Less(t, len(res.Body), len(big))

	out, err := exec.FilterJSONByID(httpx.ResponseID(res), ".id")
	require.NoError(t, err)
	assert.Equal(t, "9007199254740993", out, "64-bit integers must keep precision")

	_, err = exec.FilterJSONByID("missing", ".id")
	assert.ErrorIs(t, err, httpx.ErrBodyNotCached)
}

func TestExecute_BuiltinGeneratorsResolveOncePerExecution(t *testing.T) {
	var path, body string
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		var b bytes.Buffer
		_, _ = b.ReadFrom(r.Body)
		body = b.String()
	}))
	defer srv.Close()

	req := baseReq(srv.URL + "/{{$uuid}}")
	req.Method = domain.MethodPOST
	req.BodyFormat = domain.BodyRaw
	req.Body = "{{$uuid}}"

	_, err := httpx.NewExecutor().Execute(context.Background(), req, domain.VariableScope{})
	require.NoError(t, err)
	assert.Equal(t, "/"+body, path)
}

func TestUnresolvedVariables(t *testing.T) {
	req := baseReq("{{host}}/x")
	req.Headers = []domain.KeyValue{{Key: "Authorization", Value: "Bearer {{token}}", Enabled: true}}

	missing := httpx.UnresolvedVariables(req, domain.VariableScope{Environment: map[string]string{"host": "h"}})
	assert.Equal(t, []string{"token"}, missing)
}

func TestExecute_CharsetAndStackedEncodings(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/latin1" {
			w.Header().Set("Content-Type", "text/plain; charset=iso-8859-1")
			_, _ = w.Write([]byte{'c', 'a', 'f', 0xE9})
			return
		}

		var z bytes.Buffer
		zw := zlib.NewWriter(&z)
		_, _ = zw.Write([]byte("stacked"))
		_ = zw.Close()

		var g bytes.Buffer
		gw := gzip.NewWriter(&g)
		_, _ = gw.Write(z.Bytes())
		_ = gw.Close()

		w.Header().Set("Content-Type", "text/plain")
		w.Header().Set("Content-Encoding", "deflate, gzip")
		_, _ = w.Write(g.Bytes())
	}))
	defer srv.Close()

	exec := httpx.NewExecutor()
	res, err := exec.Execute(context.Background(), baseReq(srv.URL+"/latin1"), domain.VariableScope{})
	require.NoError(t, err)
	assert.Equal(t, "café", res.Body)

	res, err = exec.Execute(context.Background(), baseReq(srv.URL+"/stacked"), domain.VariableScope{})
	require.NoError(t, err)
	assert.Equal(t, "stacked", res.Body)
}

func TestExecute_DigestSHA256AndNoLeakToOtherHost(t *testing.T) {
	var mu sync.Mutex
	otherAuth := "untouched"
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		otherAuth = r.Header.Get("Authorization")
		mu.Unlock()
		w.Header().Set("WWW-Authenticate", `Digest realm="r", nonce="n", algorithm=SHA-256, qop="auth"`)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer other.Close()

	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, strings.Replace(other.URL, "127.0.0.1", "localhost", 1), http.StatusFound)
	}))
	defer origin.Close()

	req := baseReq(origin.URL)
	req.Auth = domain.AuthConfig{Type: domain.AuthDigest, DigestUsername: "u", DigestPassword: "p"}

	res, err := httpx.NewExecutor().Execute(context.Background(), req, domain.VariableScope{})
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, res.StatusCode)
	mu.Lock()
	assert.Empty(t, otherAuth, "no digest retry against the redirect target")
	mu.Unlock()

	// Same-host SHA-256 challenge is answered with a SHA-256 response.
	var seen string
	same := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			w.Header().Add("WWW-Authenticate", `Basic realm="x"`)
			w.Header().Add("WWW-Authenticate", `Digest realm="r", nonce="n", algorithm=SHA-256, qop="auth"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		seen = r.Header.Get("Authorization")
	}))
	defer same.Close()

	req = baseReq(same.URL + "/p")
	req.Auth = domain.AuthConfig{Type: domain.AuthDigest, DigestUsername: `u"x`, DigestPassword: "p"}
	res, err = httpx.NewExecutor().Execute(context.Background(), req, domain.VariableScope{})
	require.NoError(t, err)
	assert.Equal(t, 200, res.StatusCode)
	assert.Contains(t, seen, "algorithm=SHA-256")
	assert.Contains(t, seen, `username="u\"x"`)

	h := sha256.Sum256([]byte(`u"x:r:p`))
	assert.NotEmpty(t, hex.EncodeToString(h[:]))
}

func TestCookieJar_RejectsForeignDomainAndSuffixCookies(t *testing.T) {
	jar := httpx.NewWorkspaceCookieJar()
	u, _ := url.Parse("https://a.example.com/")

	jar.SetCookies(u, []*http.Cookie{
		{Name: "evil", Value: "1", Domain: "evil.com"},
		{Name: "super", Value: "1", Domain: "com"},
		{Name: "ok", Value: "1"},
	})

	list := jar.ListCookies()
	require.Len(t, list, 1)
	assert.Equal(t, "ok", list[0].Name)
}

func TestFilterJSON_NoEnvLeakAndBigInts(t *testing.T) {
	t.Setenv("TAPA_TEST_SECRET", "hunter2")

	out, err := httpx.FilterJSON(`{}`, `env.TAPA_TEST_SECRET`)
	require.NoError(t, err)
	assert.Equal(t, "null", out)

	out, err = httpx.FilterJSON(`{"id":12345678901234567890}`, `.id`)
	require.NoError(t, err)
	assert.Equal(t, "12345678901234567890", out)
}

func TestExecute_TimeoutBeforeHeadersStillErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	}))
	defer srv.Close()

	req := baseReq(srv.URL)
	req.TimeoutMs = 100
	_, err := httpx.NewExecutor().Execute(context.Background(), req, domain.VariableScope{})
	require.Error(t, err)
}

func TestExecute_SigV4SendsSessionTokenForTemporaryCredentials(t *testing.T) {
	var gotToken, gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotToken = r.Header.Get("X-Amz-Security-Token")
		gotAuth = r.Header.Get("Authorization")
	}))
	defer srv.Close()

	req := baseReq(srv.URL)
	req.Auth = domain.AuthConfig{
		Type: domain.AuthAWSSigV4, AWSAccessKey: "AKIDEXAMPLE", AWSSecretKey: "secret",
		AWSSessionToken: "temp-session-token", AWSRegion: "eu-west-1", AWSService: "execute-api",
	}

	_, err := httpx.NewExecutor().Execute(context.Background(), req, domain.VariableScope{})
	require.NoError(t, err)

	assert.Equal(t, "temp-session-token", gotToken)
	assert.Contains(t, gotAuth, "AWS4-HMAC-SHA256")
	assert.Contains(t, gotAuth, "x-amz-security-token", "the token header must be part of the signature")
}
