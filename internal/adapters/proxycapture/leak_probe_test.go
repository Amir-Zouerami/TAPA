package proxycapture_test

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/proxycapture"
)

func settled() int {
	for i := 0; i < 10; i++ {
		runtime.GC()
		time.Sleep(30 * time.Millisecond)
	}

	return runtime.NumGoroutine()
}

// TestStartStopCyclesAndOpenTunnelsDoNotLeak restarts the proxy repeatedly, each time leaving a
// CONNECT tunnel open when it stops, and checks every goroutine and socket is released.
func TestStartStopCyclesAndOpenTunnelsDoNotLeak(t *testing.T) {
	upstream, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	defer upstream.Close()

	go func() {
		for {
			c, err := upstream.Accept()
			if err != nil {
				return
			}

			go func() { _, _ = c.Read(make([]byte, 1)); _ = c.Close() }()
		}
	}()

	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	defer web.Close()

	p := proxycapture.New()
	ctx := context.Background()

	warm, err := p.Start(0)
	require.NoError(t, err)
	_ = p.Stop(ctx)
	_ = warm

	baseline := settled()

	for i := 0; i < 15; i++ {
		st, err := p.Start(0)
		require.NoError(t, err)

		proxyURL, _ := url.Parse(st.BaseURL)
		client := &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL), DisableKeepAlives: true}}
		resp, err := client.Get(web.URL)
		require.NoError(t, err)
		_ = resp.Body.Close()

		// An open tunnel at stop time.
		conn, err := net.Dial("tcp", proxyURL.Host)
		require.NoError(t, err)
		_, _ = conn.Write([]byte("CONNECT " + upstream.Addr().String() + " HTTP/1.1\r\nHost: " + upstream.Addr().String() + "\r\n\r\n"))
		_, _ = conn.Read(make([]byte, 64))

		require.NoError(t, p.Stop(ctx))
		_ = conn.Close()
	}

	time.Sleep(300 * time.Millisecond)

	after := settled()
	t.Logf("goroutines: baseline=%d after=%d", baseline, after)
	assert.LessOrEqual(t, after, baseline+3)
}
