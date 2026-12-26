package httpx

import (
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/http/httpproxy"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// proxyFunc picks the proxy for one outgoing request; nil means "connect directly".
type proxyFunc func(*url.URL) (*url.URL, error)

// systemProxyTTL is how long a platform proxy lookup is reused, so a changed system setting is
// picked up without running the lookup (a process on macOS) for every request.
const systemProxyTTL = 30 * time.Second

// osProxy is what the operating system says about proxies: the servers and bypass list, and
// whether plain host names (no dot, such as "intranet") skip the proxy, which Windows calls
// "<local>" and the environment-variable format cannot express.
type osProxy struct {
	config           *httpproxy.Config
	bypassPlainHosts bool
}

// proxyFunc builds the lookup for this configuration.
func (o osProxy) proxyFunc() proxyFunc {
	inner := o.config.ProxyFunc()

	if !o.bypassPlainHosts {
		return inner
	}

	return func(u *url.URL) (*url.URL, error) {
		if isPlainHostName(u.Hostname()) {
			return nil, nil
		}

		return inner(u)
	}
}

// isPlainHostName reports a single-label name such as "intranet" (not an IP address, not dotted).
func isPlainHostName(host string) bool {
	return host != "" && !strings.ContainsAny(host, ".:")
}

// osProxyConfig reads the operating system's own proxy settings. Linux has no single store, so it
// reports nothing there and relies on the environment variables. Set per platform.
var osProxyConfig = func() *osProxy { return nil }

var systemProxy = &cachedProxy{ttl: systemProxyTTL}

type cachedProxy struct {
	mu   sync.Mutex
	ttl  time.Duration
	at   time.Time
	call proxyFunc
}

func (c *cachedProxy) fn() proxyFunc {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.call == nil || time.Since(c.at) >= c.ttl {
		c.call = buildSystemProxy()
		c.at = time.Now()
	}

	return c.call
}

// buildSystemProxy prefers the standard environment variables (HTTP_PROXY, HTTPS_PROXY, ALL_PROXY,
// NO_PROXY), then falls back to the operating system's settings.
func buildSystemProxy() proxyFunc {
	env := httpproxy.FromEnvironment()
	if env.HTTPProxy != "" || env.HTTPSProxy != "" {
		return env.ProxyFunc()
	}

	if all := firstEnv("ALL_PROXY", "all_proxy"); all != "" {
		cfg := httpproxy.Config{HTTPProxy: all, HTTPSProxy: all, NoProxy: env.NoProxy}

		return cfg.ProxyFunc()
	}

	if o := osProxyConfig(); o != nil && o.config != nil {
		return o.proxyFunc()
	}

	return env.ProxyFunc()
}

func firstEnv(names ...string) string {
	for _, n := range names {
		if v := strings.TrimSpace(os.Getenv(n)); v != "" {
			return v
		}
	}

	return ""
}

// proxyFor resolves the request's proxy policy:
//  1. a proxy URL on the request itself always wins;
//  2. the "no proxy" setting connects directly;
//  3. a custom proxy from settings (with its bypass list) is used next;
//  4. otherwise the system proxy applies.
func proxyFor(req domain.Request) (proxyFunc, error) {
	if raw := strings.TrimSpace(req.ProxyURL); raw != "" {
		parsed, err := parseProxyURL(raw)
		if err != nil {
			return nil, err
		}

		if strings.TrimSpace(req.ProxyBypass) == "" {
			return func(*url.URL) (*url.URL, error) { return parsed, nil }, nil
		}

		cfg := httpproxy.Config{HTTPProxy: raw, HTTPSProxy: raw, NoProxy: req.ProxyBypass}

		return cfg.ProxyFunc(), nil
	}

	if req.ProxyOff {
		return nil, nil
	}

	// Looked up per request (the lookup itself is cached), so pooled transports follow changes
	// to the system proxy instead of keeping the one that was current when they were created.
	return func(u *url.URL) (*url.URL, error) { return systemProxy.fn()(u) }, nil
}

// proxyUsedFor reports which proxy a request to target goes through, without credentials.
func proxyUsedFor(req domain.Request, target *url.URL) string {
	fn, err := proxyFor(req)
	if err != nil || fn == nil {
		return ""
	}

	u, err := fn(target)
	if err != nil || u == nil {
		return ""
	}

	return u.Redacted()
}

// transportProxy adapts a proxyFunc to http.Transport.Proxy (nil means direct connections).
func transportProxy(fn proxyFunc) func(*http.Request) (*url.URL, error) {
	if fn == nil {
		return nil
	}

	return func(r *http.Request) (*url.URL, error) { return fn(r.URL) }
}

// SystemProxy is http.Transport.Proxy for connections that have no per-request settings (for
// example realtime sockets): it follows the environment variables and then the OS settings.
func SystemProxy(r *http.Request) (*url.URL, error) {
	return systemProxy.fn()(r.URL)
}

// ProxyFuncForOptions resolves a proxy function from explicit settings: off connects directly,
// rawURL/bypass uses a custom proxy, and otherwise the system proxy (env vars then OS) applies.
func ProxyFuncForOptions(off bool, rawURL, bypass string) (func(*url.URL) (*url.URL, error), error) {
	return proxyFor(domain.Request{
		ProxyOff:    off,
		ProxyURL:    rawURL,
		ProxyBypass: bypass,
	})
}
