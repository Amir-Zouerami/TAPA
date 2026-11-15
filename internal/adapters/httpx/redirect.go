package httpx

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx/sensitive"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

const defaultMaxRedirects = 10

// redirectPolicy implements the client's CheckRedirect and records the hops it follows.
//
// Credential rule: when a redirect changes origin (scheme, host or port), every
// credential-bearing header is removed from the follow-up request. That covers Authorization,
// Proxy-Authorization and Cookie (which net/http already strips on a host change), plus any
// header whose name looks sensitive (see the sensitive package) and the configured API-key
// header, wherever it came from. Plain headers such as Accept or Content-Type still travel.
// Once removed a header is not restored if a later hop returns to the original origin.
type redirectPolicy struct {
	follow       bool
	maxHops      int
	stripReferer bool
	apiKeyHeader string // lower-cased, empty unless the API key is sent as a header

	hops      []domain.RedirectHop
	limitHit  bool
	lastStart time.Time
}

func newRedirectPolicy(req domain.Request, scopes domain.VariableScope) *redirectPolicy {
	maxHops := req.MaxRedirects
	if maxHops <= 0 {
		maxHops = defaultMaxRedirects
	}

	p := &redirectPolicy{
		follow:       req.FollowRedirects,
		maxHops:      maxHops,
		stripReferer: req.StripReferer,
		lastStart:    time.Now(),
	}

	if req.Auth.Type == domain.AuthAPIKey && req.Auth.APIKeyIn != "query" {
		name, _ := domain.ResolveTemplate(req.Auth.APIKeyName, scopes)
		p.apiKeyHeader = strings.ToLower(strings.TrimSpace(name))
	}

	return p
}

// checkRedirect is installed as http.Client.CheckRedirect.
func (p *redirectPolicy) checkRedirect(next *http.Request, via []*http.Request) error {
	if !p.follow {
		return http.ErrUseLastResponse
	}

	// via includes the original request, so len(via)-1 redirects have been followed so far.
	if len(via) > p.maxHops {
		// Hand back the last 3xx response instead of an error so the user keeps the hop list.
		p.limitHit = true
		return http.ErrUseLastResponse
	}

	prevStatus := 0
	if next.Response != nil {
		prevStatus = next.Response.StatusCode
	}

	p.hops = append(p.hops, domain.RedirectHop{
		URL:        next.URL.String(),
		StatusCode: prevStatus,
		DurationMs: float64(time.Since(p.lastStart).Microseconds()) / 1000.0,
	})
	p.lastStart = time.Now()

	if p.stripReferer {
		next.Header.Del("Referer")
	}

	if len(via) > 0 && !sameOrigin(via[len(via)-1].URL, next.URL) {
		p.stripCredentials(next.Header)
	}

	return nil
}

func (p *redirectPolicy) stripCredentials(h http.Header) {
	for name := range h {
		lower := strings.ToLower(name)
		if sensitive.IsHeaderName(name) || (p.apiKeyHeader != "" && lower == p.apiKeyHeader) {
			delete(h, name)
		}
	}
}

// sameOrigin compares scheme, host name and effective port.
func sameOrigin(a, b *url.URL) bool {
	return strings.EqualFold(a.Scheme, b.Scheme) &&
		strings.EqualFold(a.Hostname(), b.Hostname()) &&
		effectivePort(a) == effectivePort(b)
}

func effectivePort(u *url.URL) string {
	if port := u.Port(); port != "" {
		return port
	}

	if strings.EqualFold(u.Scheme, "https") {
		return "443"
	}

	return "80"
}

// scopedJar hides jar cookies whose names the request set explicitly, so the explicit value
// is the only one sent. Stored cookies are still updated from responses.
type scopedJar struct {
	base *WorkspaceCookieJar
	skip map[string]struct{}
}

func (j scopedJar) SetCookies(u *url.URL, cookies []*http.Cookie) {
	j.base.SetCookies(u, cookies)
}

func (j scopedJar) Cookies(u *url.URL) []*http.Cookie {
	all := j.base.Cookies(u)
	if len(j.skip) == 0 {
		return all
	}

	kept := make([]*http.Cookie, 0, len(all))
	for _, c := range all {
		if _, explicit := j.skip[c.Name]; !explicit {
			kept = append(kept, c)
		}
	}

	return kept
}
