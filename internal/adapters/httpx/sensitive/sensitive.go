// Package sensitive decides which header, query, form and JSON key names carry credentials.
//
// It is shared by the HTTP executor (which strips such headers on cross-origin redirects) and the
// importers (which redact them from history, exports and sync). Matching is by name only, never by
// value, and errs on the side of redacting.
package sensitive

import "strings"

// Redacted replaces secret values in scrubbed output.
const Redacted = "***REDACTED***"

var exactNames = map[string]struct{}{
	"authorization":       {},
	"proxy_authorization": {},
	"cookie":              {},
	"set_cookie":          {},
	"www_authenticate":    {},
	"key":                 {},
	"sig":                 {},
	"pass":                {},
	"pwd":                 {},
	"auth":                {},
	"code":                {},
	"otp":                 {},
	"pin":                 {},
}

// nameFragments are substrings (after normalisation) that mark a name as credential-bearing.
var nameFragments = []string{
	"token", "secret", "passw", "passwd", "apikey", "api_key", "accesskey", "access_key",
	"privatekey", "private_key", "credential", "signature", "session", "jwt", "bearer",
	"csrf", "xsrf", "otp_", "_otp",
}

// normalize lowercases a name and turns separators (-, ., space) into underscores.
func normalize(name string) string {
	n := strings.ToLower(strings.TrimSpace(name))
	return strings.NewReplacer("-", "_", ".", "_", " ", "_").Replace(n)
}

// IsName reports whether a header, query-parameter, form-field or JSON key name looks like it
// carries a credential (token, secret, password, API key, signature, session, cookie, ...).
func IsName(name string) bool {
	n := normalize(name)
	if n == "" {
		return false
	}

	if _, ok := exactNames[n]; ok {
		return true
	}

	for _, frag := range nameFragments {
		if strings.Contains(n, frag) {
			return true
		}
	}

	if strings.HasSuffix(n, "_key") || strings.HasSuffix(n, "_auth") || strings.HasPrefix(n, "auth_") {
		return true
	}

	if strings.Contains(n, "auth") && !strings.Contains(n, "author") {
		return true
	}

	return false
}

// IsHeaderName is IsName for HTTP header names; it exists so call sites read clearly.
func IsHeaderName(name string) bool {
	return IsName(name)
}
