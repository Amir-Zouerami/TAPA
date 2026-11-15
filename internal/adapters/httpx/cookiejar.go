package httpx

import (
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/publicsuffix"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

type cookieEntry struct {
	cookie   domain.WorkspaceCookie
	hostOnly bool
	expTime  time.Time
}

// WorkspaceCookieJar wraps net/http/cookiejar.Jar with an inspectable index
// so the UI can list, filter, delete, and clear session cookies across requests.
type WorkspaceCookieJar struct {
	mu      sync.RWMutex
	jar     *cookiejar.Jar
	entries map[string]cookieEntry
}

// NewWorkspaceCookieJar creates a thread-safe RFC 6265 cookie jar.
func NewWorkspaceCookieJar() *WorkspaceCookieJar {
	return &WorkspaceCookieJar{
		jar:     newStdJar(),
		entries: make(map[string]cookieEntry),
	}
}

// maxIndexedCookies bounds the inspection index (the jar itself applies its own per-domain limits).
const maxIndexedCookies = 5000

// newStdJar builds the underlying jar with the public suffix list, so a response cannot set a
// cookie for a whole TLD such as .com or .co.uk.
func newStdJar() *cookiejar.Jar {
	jar, _ := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	return jar
}

// accepted reports whether the underlying jar kept the cookie. net/http/cookiejar silently
// rejects cookies whose Domain does not match the responding host or is a public suffix; those
// must not appear in the UI index because they will never be sent.
func (j *WorkspaceCookieJar) accepted(c *http.Cookie, dom, path string, u *url.URL) bool {
	scheme := "http"
	if c.Secure || (u != nil && u.Scheme == "https") {
		scheme = "https"
	}

	probe := &url.URL{Scheme: scheme, Host: strings.TrimPrefix(dom, "."), Path: path}
	for _, kept := range j.jar.Cookies(probe) {
		if kept.Name == c.Name {
			return true
		}
	}

	return false
}

// SetCookies implements http.CookieJar while indexing stored cookies for UI inspection.
func (j *WorkspaceCookieJar) SetCookies(u *url.URL, cookies []*http.Cookie) {
	j.mu.Lock()
	defer j.mu.Unlock()

	j.jar.SetCookies(u, cookies)
	now := time.Now()
	for _, c := range cookies {
		dom := c.Domain
		hostOnly := false
		if dom == "" && u != nil {
			dom = u.Hostname()
			hostOnly = true
		}

		path := c.Path
		if path == "" {
			path = defaultCookiePath(u)
		}

		key := cookieIndexKey(dom, path, c.Name)
		if c.MaxAge < 0 {
			delete(j.entries, key)
			continue
		}

		if !j.accepted(c, dom, path, u) {
			delete(j.entries, key)
			continue
		}

		if _, exists := j.entries[key]; !exists && len(j.entries) >= maxIndexedCookies {
			continue
		}

		var expTime time.Time
		if c.MaxAge > 0 {
			expTime = now.Add(time.Duration(c.MaxAge) * time.Second)
		} else if !c.Expires.IsZero() {
			if c.Expires.Before(now) {
				delete(j.entries, key)
				continue
			}

			expTime = c.Expires
		}

		exp := ""
		if !expTime.IsZero() {
			exp = expTime.UTC().Format(time.RFC3339)
		}

		j.entries[key] = cookieEntry{
			cookie: domain.WorkspaceCookie{
				Domain:   dom,
				Path:     path,
				Name:     c.Name,
				Value:    c.Value,
				Expires:  exp,
				Secure:   c.Secure,
				HTTPOnly: c.HttpOnly,
			},
			hostOnly: hostOnly,
			expTime:  expTime,
		}
	}
}

// Cookies implements http.CookieJar.
func (j *WorkspaceCookieJar) Cookies(u *url.URL) []*http.Cookie {
	j.mu.RLock()
	defer j.mu.RUnlock()
	return j.jar.Cookies(u)
}

// ListCookies returns all active indexed cookies sorted by domain, path, and name.
func (j *WorkspaceCookieJar) ListCookies() []domain.WorkspaceCookie {
	j.mu.Lock()
	defer j.mu.Unlock()
	now := time.Now()
	out := make([]domain.WorkspaceCookie, 0, len(j.entries))
	for k, e := range j.entries {
		if !e.expTime.IsZero() && e.expTime.Before(now) {
			delete(j.entries, k)
			continue
		}

		out = append(out, e.cookie)
	}

	sort.Slice(out, func(i, k int) bool {
		if out[i].Domain != out[k].Domain {
			return out[i].Domain < out[k].Domain
		}

		if out[i].Path != out[k].Path {
			return out[i].Path < out[k].Path
		}

		return out[i].Name < out[k].Name
	})
	return out
}

// DeleteCookie expires a cookie from the underlying jar and removes it from the index.
func (j *WorkspaceCookieJar) DeleteCookie(dom, path, name string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	key := cookieIndexKey(dom, path, name)
	entry, ok := j.entries[key]
	delete(j.entries, key)
	if dom != "" {
		u := &url.URL{Scheme: "https", Host: strings.TrimPrefix(dom, "."), Path: path}
		c := &http.Cookie{
			Name:    name,
			Path:    path,
			MaxAge:  -1,
			Expires: time.Unix(1, 0),
		}

		if !ok || !entry.hostOnly {
			c.Domain = dom
		}

		j.jar.SetCookies(u, []*http.Cookie{c})
	}
}

// Clear resets the cookie jar and clears all stored entries.
func (j *WorkspaceCookieJar) Clear() {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.jar = newStdJar()
	j.entries = make(map[string]cookieEntry)
}

func defaultCookiePath(u *url.URL) string {
	if u == nil || u.Path == "" || !strings.HasPrefix(u.Path, "/") {
		return "/"
	}

	idx := strings.LastIndex(u.Path, "/")
	if idx <= 0 {
		return "/"
	}

	return u.Path[:idx]
}

func cookieIndexKey(dom, path, name string) string {
	return strings.ToLower(dom) + "|" + path + "|" + name
}
