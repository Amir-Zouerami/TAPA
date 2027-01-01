package httpx_test

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestSendErrors_AreActionableAndKeepTheCause(t *testing.T) {
	t.Run("timeout names the limit and where to change it", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
		defer srv.Close()

		req := baseReq(srv.URL)
		req.TimeoutMs = 200

		_, err := httpx.NewExecutor().Execute(context.Background(), req, domain.VariableScope{})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "timed out after 200 ms")
		assert.Contains(t, err.Error(), "Transport tab")
		assert.ErrorIs(t, err, context.DeadlineExceeded)
	})

	t.Run("cancel is described as a cancel", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
		defer srv.Close()

		ctx, cancel := context.WithCancel(context.Background())
		go func() { time.Sleep(100 * time.Millisecond); cancel() }()

		_, err := httpx.NewExecutor().Execute(ctx, baseReq(srv.URL), domain.VariableScope{})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "cancelled")
		assert.ErrorIs(t, err, context.Canceled)
	})

	t.Run("untrusted certificate points at Verify SSL", func(t *testing.T) {
		srv := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		defer srv.Close()

		_, err := httpx.NewExecutor().Execute(context.Background(), baseReq(srv.URL), domain.VariableScope{})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "certificate could not be verified")
		assert.Contains(t, err.Error(), "Verify SSL")
	})

	t.Run("connection refused names the address", func(t *testing.T) {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)

		addr := ln.Addr().String()
		require.NoError(t, ln.Close())

		_, err = httpx.NewExecutor().Execute(context.Background(), baseReq("http://"+addr), domain.VariableScope{})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "connection refused by "+addr)
	})

	t.Run("unknown host says the lookup failed", func(t *testing.T) {
		for _, k := range []string{
			"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "NO_PROXY",
			"http_proxy", "https_proxy", "all_proxy", "no_proxy",
		} {
			t.Setenv(k, "")
		}

		// Some networks (captive portals, wildcard DNS) answer for names that do not exist; the
		// behaviour under test cannot be produced there.
		if addrs, err := net.LookupHost("no-such-host.invalid"); err == nil && len(addrs) > 0 {
			t.Skip("this network resolves invalid host names")
		}

		// A generous timeout: the lookup answer comes from the real resolver, which can be slow on a
		// busy machine, and a timeout is a different error than the one this case checks.
		req := baseReq("http://no-such-host.invalid/")
		req.TimeoutMs = 30000
		req.ProxyOff = true

		_, err := httpx.NewExecutor().Execute(context.Background(), req, domain.VariableScope{})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "could not find host")
	})
}
