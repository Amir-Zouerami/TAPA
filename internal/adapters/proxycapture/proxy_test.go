package proxycapture_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/proxycapture"
)

func TestServer_CapturesHTTPProxyTrafficAndConvertsRequests(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("X-Upstream", "ok")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("echo:" + string(body)))
	}))
	defer upstream.Close()

	srv := proxycapture.New()
	status, err := srv.Start(0)
	require.NoError(t, err)
	require.True(t, status.Running)
	defer func() { _ = srv.Stop(context.Background()) }()

	proxyURL, err := url.Parse(status.BaseURL)
	require.NoError(t, err)
	client := &http.Client{
		Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)},
	}

	req, err := http.NewRequest(http.MethodPost, upstream.URL+"/items?a=1", strings.NewReader(`{"hello":"proxy"}`))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Equal(t, `echo:{"hello":"proxy"}`, string(respBytes))

	after := srv.Status()
	require.Len(t, after.Entries, 1)
	assert.Equal(t, http.StatusCreated, after.Entries[0].StatusCode)
	assert.Equal(t, `{"hello":"proxy"}`, after.Entries[0].Body)

	reqs := srv.SnapshotRequests([]string{after.Entries[0].ID}, "col-1")
	require.Len(t, reqs, 1)
	assert.Equal(t, "col-1", reqs[0].CollectionID)
	assert.Equal(t, upstream.URL+"/items?a=1", reqs[0].URL)
}

func TestProxy_RejectsOriginFormAndSelfLoop(t *testing.T) {
	p := proxycapture.New()
	status, err := p.Start(0)
	require.NoError(t, err)
	defer p.Stop(context.Background())

	// Origin-form request, as a DNS-rebinding web page would send it.
	req, _ := http.NewRequest(http.MethodGet, status.BaseURL+"/secret", nil)
	req.Host = "internal.example:8080"
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	_ = resp.Body.Close()
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// Absolute-form request aimed back at the proxy.
	proxyURL, _ := url.Parse(status.BaseURL)
	client := &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)}}
	resp, err = client.Get(status.BaseURL + "/loop")
	require.NoError(t, err)
	_ = resp.Body.Close()
	assert.Equal(t, http.StatusLoopDetected, resp.StatusCode)
}

func TestSnapshotRequests_ScrubsCapturedCredentials(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }))
	defer upstream.Close()

	p := proxycapture.New()
	status, err := p.Start(0)
	require.NoError(t, err)
	defer p.Stop(context.Background())

	proxyURL, _ := url.Parse(status.BaseURL)
	client := &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)}}
	req, _ := http.NewRequest(http.MethodPost, upstream.URL+"/x?api_key=SECRET1&page=2", strings.NewReader(`{"password":"SECRET2","name":"ok"}`))
	req.Header.Set("Authorization", "Bearer SECRET3")
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	require.NoError(t, err)
	_ = resp.Body.Close()

	saved := p.SnapshotRequests(nil, "col-1")
	require.NotEmpty(t, saved)

	var dump strings.Builder
	for _, r := range saved {
		dump.WriteString(r.Name + r.URL + r.Body)
		for _, h := range r.Headers {
			dump.WriteString(h.Key + h.Value)
		}
	}
	for _, secret := range []string{"SECRET1", "SECRET2", "SECRET3"} {
		assert.NotContains(t, dump.String(), secret)
	}
	assert.Contains(t, dump.String(), "page=2")
	assert.Contains(t, dump.String(), `"name": "ok"`)
}
