// Package redact removes credentials and sensitive values from requests, responses, test
// assertions, diffs, logs, URLs, exports, and history snapshots.
//
// Matching is by key/header name or against known stored secret strings, and errs on the side of
// redacting.
package redact

import "strings"

// Placeholder replaces secret values in scrubbed output.
const Placeholder = "***REDACTED***"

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

var nameFragments = []string{
	"token", "secret", "passw", "passwd", "apikey", "api_key", "accesskey", "access_key",
	"privatekey", "private_key", "credential", "signature", "session", "jwt", "bearer",
	"csrf", "xsrf", "otp_", "_otp",
}

func normalize(name string) string {
	n := strings.ToLower(strings.TrimSpace(name))
	return strings.NewReplacer("-", "_", ".", "_", " ", "_").Replace(n)
}

// IsSensitiveName reports whether a header, query-parameter, form-field, or JSON key name looks
// like it carries a credential.
func IsSensitiveName(name string) bool {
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

// IsSensitiveHeaderName is IsSensitiveName for HTTP header names.
func IsSensitiveHeaderName(name string) bool {
	return IsSensitiveName(name)
}
