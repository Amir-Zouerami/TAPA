// Package httpguard holds the transport rules shared by TAPA's bearer-token HTTP clients
// (BYOB sync and Schematica): endpoints must use HTTPS unless they point at the local machine,
// and redirects may never change host or downgrade the scheme.
package httpguard

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// AllowInsecureEnv, when set to "1", lets users knowingly talk to plain-HTTP endpoints
// (for example a self-hosted server on a trusted LAN).
const AllowInsecureEnv = "TAPA_ALLOW_INSECURE_HTTP"

// ErrInsecureEndpoint is returned for a non-HTTPS endpoint on a non-loopback host.
var ErrInsecureEndpoint = errors.New("endpoint must use https (plain http is only allowed for localhost)")

// RequireSecureURL validates raw as an absolute http(s) URL and rejects plain HTTP unless the
// host is loopback or the user opted in through AllowInsecureEnv.
func RequireSecureURL(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return nil, fmt.Errorf("invalid endpoint URL: %w", err)
	}

	if u.Host == "" {
		return nil, fmt.Errorf("invalid endpoint URL %q: missing host", raw)
	}

	switch strings.ToLower(u.Scheme) {
	case "https":
		return u, nil
	case "http":
		if isLoopback(u.Hostname()) || os.Getenv(AllowInsecureEnv) == "1" {
			return u, nil
		}

		return nil, fmt.Errorf("%w: %s (set %s=1 to override)", ErrInsecureEndpoint, u.Host, AllowInsecureEnv)
	default:
		return nil, fmt.Errorf("unsupported endpoint scheme %q", u.Scheme)
	}
}

// NewClient returns an HTTP client with the given timeout that refuses redirects leaving the
// original host or downgrading https to http, so bearer tokens are never re-sent elsewhere.
func NewClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("stopped after 5 redirects")
			}

			first := via[0].URL
			if !strings.EqualFold(req.URL.Host, first.Host) {
				return fmt.Errorf("refusing redirect from %s to a different host %s", first.Host, req.URL.Host)
			}

			if first.Scheme == "https" && req.URL.Scheme != "https" {
				return errors.New("refusing redirect that downgrades https to http")
			}

			return nil
		},
	}
}

// Snippet returns a short single-line excerpt of an error response body for error messages.
func Snippet(body []byte) string {
	const max = 200

	text := strings.Join(strings.Fields(string(body)), " ")
	if len(text) > max {
		text = text[:max] + "..."
	}

	return text
}

func isLoopback(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}

	ip := net.ParseIP(host)

	return ip != nil && ip.IsLoopback()
}
