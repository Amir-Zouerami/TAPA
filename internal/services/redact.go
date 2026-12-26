package services

import (
	"net/url"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

// historyResponseBodyLimit caps how much of a response body is persisted per history entry.
const historyResponseBodyLimit = 256 << 10

// historyResponse returns the scrubbed, bounded response stored next to a history entry.
func historyResponse(res domain.ExecutionResult) *domain.ExecutionResult {
	out := redact.ScrubExecutionResult(res)

	if len(out.Body) > historyResponseBodyLimit {
		out.Body = truncateForHistory(out.Body, historyResponseBodyLimit)
		out.BodyTruncated = true
	}

	return &out
}

// historyBodyLimit caps how much of a request body is persisted per history entry.
const historyBodyLimit = 64 << 10

// minMaskedSecretLen avoids masking every occurrence of a one- or two-character secret value.
const minMaskedSecretLen = 3

var sensitiveParamNames = map[string]struct{}{
	"api_key": {}, "apikey": {}, "api-key": {}, "key": {}, "token": {}, "access_token": {}, "id_token": {},
	"refresh_token": {}, "secret": {}, "client_secret": {}, "password": {}, "passwd": {}, "pwd": {},
	"sig": {}, "signature": {}, "auth": {}, "authorization": {},
}

func isSensitiveParam(name string) bool {
	_, ok := sensitiveParamNames[strings.ToLower(strings.TrimSpace(name))]
	return ok
}

// truncateForHistory shortens s to limit bytes on a rune boundary and marks the cut.
func truncateForHistory(s string, limit int) string {
	if len(s) <= limit {
		return s
	}

	cut := limit
	for cut > 0 && !isRuneStart(s[cut]) {
		cut--
	}

	return s[:cut] + "\n...[truncated]"
}

func isRuneStart(b byte) bool {
	return b&0xC0 != 0x80
}

// redactForHistory returns a copy of req that is safe and bounded to persist in history: credentials
// and sensitive fields scrubbed, URL secrets masked, bodies truncated, local file paths dropped.
func redactForHistory(req domain.Request) domain.Request {
	out := redact.ScrubRequestSecrets(req)

	out.URL = redactURLQuery(stripUserinfo(out.URL), nil)
	out.Body = truncateForHistory(out.Body, historyBodyLimit)
	out.GraphQL.Query = truncateForHistory(out.GraphQL.Query, historyBodyLimit)
	out.GraphQL.Variables = truncateForHistory(out.GraphQL.Variables, historyBodyLimit)
	out.BinaryFilePath = ""
	out.CACertPath = ""
	out.ClientCertPath = ""
	out.ClientKeyPath = ""

	out.PathParams = scrubSecretKVs(out.PathParams)

	out.FormData = make([]domain.MultipartField, len(req.FormData))
	for i, f := range req.FormData {
		f.FilePath = ""
		f.Value = truncateForHistory(f.Value, historyBodyLimit)
		out.FormData[i] = f
	}

	return out
}

func scrubSecretKVs(items []domain.KeyValue) []domain.KeyValue {
	if len(items) == 0 {
		return items
	}

	out := cloneKVs(items)
	for i := range out {
		if out[i].IsSecret && out[i].Value != "" {
			out[i].Value = domain.RedactedPlaceholder
		}
	}

	return out
}

// stripUserinfo removes user:password@ from the authority of a URL, preserving the rest verbatim
// (including {{templates}} that url.Parse would mangle when re-serialized).
func stripUserinfo(raw string) string {
	schemeEnd := strings.Index(raw, "://")
	if schemeEnd < 0 {
		return raw
	}

	rest := raw[schemeEnd+3:]

	authorityEnd := len(rest)
	if i := strings.IndexAny(rest, "/?#"); i >= 0 {
		authorityEnd = i
	}

	at := strings.LastIndex(rest[:authorityEnd], "@")
	if at < 0 {
		return raw
	}

	return raw[:schemeEnd+3] + rest[at+1:]
}

// redactURLQuery masks the value of every query parameter whose name is sensitive or listed in
// extra, keeping order and the original encoding of everything else.
func redactURLQuery(raw string, extra map[string]bool) string {
	base, query, found := strings.Cut(raw, "?")
	if !found {
		return raw
	}

	query, fragment, hasFragment := strings.Cut(query, "#")

	pairs := strings.Split(query, "&")
	for i, pair := range pairs {
		name, _, hasValue := strings.Cut(pair, "=")
		if !hasValue {
			continue
		}

		decoded, err := url.QueryUnescape(name)
		if err != nil {
			decoded = name
		}

		if isSensitiveParam(decoded) || extra[strings.ToLower(decoded)] {
			pairs[i] = name + "=" + domain.RedactedPlaceholder
		}
	}

	out := base + "?" + strings.Join(pairs, "&")
	if hasFragment {
		out += "#" + fragment
	}

	return out
}

// maskSecretValues replaces every occurrence of a known secret value (plain or URL-escaped).
func maskSecretValues(text string, secrets []string) string {
	for _, sec := range secrets {
		if len(sec) < minMaskedSecretLen {
			continue
		}

		for _, form := range []string{sec, url.QueryEscape(sec), url.PathEscape(sec)} {
			text = strings.ReplaceAll(text, form, domain.RedactedPlaceholder)
		}
	}

	return text
}

// redactResolvedURL prepares the resolved URL for history: userinfo removed, values that came from
// secret sources masked wherever they appear (path, query, anywhere), plus parameters secret by name.
func redactResolvedURL(rawURL string, req domain.Request, secrets []string) string {
	if rawURL == "" {
		return ""
	}

	extra := make(map[string]bool)

	for _, qp := range req.QueryParams {
		if qp.IsSecret && qp.Key != "" {
			extra[strings.ToLower(qp.Key)] = true
		}
	}

	if req.Auth.Type == domain.AuthAPIKey && strings.EqualFold(req.Auth.APIKeyIn, "query") && req.Auth.APIKeyName != "" {
		extra[strings.ToLower(req.Auth.APIKeyName)] = true
	}

	out := redactURLQuery(stripUserinfo(rawURL), extra)

	return maskSecretValues(out, secrets)
}
