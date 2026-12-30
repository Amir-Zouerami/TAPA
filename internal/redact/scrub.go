package redact

import (
	"encoding/json"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

const (
	maxScrubDepth     = 64
	minKnownSecretLen = 4
)

var (
	templateOnly = regexp.MustCompile(`^\s*\{\{[^{}]+\}\}\s*$`)
	urlUserinfo  = regexp.MustCompile(`^([a-zA-Z][a-zA-Z0-9+.-]*://[^/@?#:]*):([^/@?#]*)@`)
)

// ScrubAuthConfig replaces every credential that is set with Placeholder and leaves empty ones empty.
func ScrubAuthConfig(auth domain.AuthConfig) domain.AuthConfig {
	for _, field := range auth.SecretFields() {
		if *field.Value != "" {
			*field.Value = Placeholder
		}
	}

	return auth
}

// ScrubCollection returns a copy of col with shared auth, sensitive shared headers and secret variables scrubbed.
func ScrubCollection(col domain.Collection) domain.Collection {
	col.SharedAuth = ScrubAuthConfig(col.SharedAuth)
	col.SharedHeaders = scrubKeyValues(col.SharedHeaders, true)
	col.Variables = ScrubVariables(col.Variables)

	return col
}

// ScrubFolder returns a copy of f with shared auth and sensitive shared headers scrubbed.
func ScrubFolder(f domain.Folder) domain.Folder {
	f.SharedAuth = ScrubAuthConfig(f.SharedAuth)
	f.SharedHeaders = scrubKeyValues(f.SharedHeaders, true)

	return f
}

// ScrubExample returns a copy of a saved response example safe to export or return to agents.
func ScrubExample(ex domain.RequestExample) domain.RequestExample {
	ex = ScrubExampleRequest(ex)
	ex.Headers = scrubKeyValues(ex.Headers, true)
	ex.Body = scrubBody(ex.Body, domain.BodyRaw)

	return ex
}

// ScrubExampleRequest hides credentials in the request half of an example's snapshot and in its
// cookies, leaving the response status, headers and body as they were saved. It is applied when an
// example is stored, so the request that earned the response never persists a password or token.
func ScrubExampleRequest(ex domain.RequestExample) domain.RequestExample {
	ex.Cookies = scrubKeyValues(ex.Cookies, true)

	if ex.Request != nil {
		req := *ex.Request
		req.URL = ScrubURL(req.URL)
		req.Headers = scrubKeyValues(req.Headers, true)
		req.Body = scrubBody(req.Body, domain.BodyRaw)
		ex.Request = &req
	}

	return ex
}

// ScrubVariables replaces secret variable values with Placeholder without mutating the input slice.
func ScrubVariables(vars []domain.KeyValue) []domain.KeyValue {
	if len(vars) == 0 {
		return nil
	}

	clean := make([]domain.KeyValue, len(vars))
	copy(clean, vars)

	for i := range clean {
		if clean[i].IsSecret || IsSensitiveName(clean[i].Key) {
			clean[i].Value = Placeholder
		}
	}

	return clean
}

// ScrubRequestSecrets returns a copy of req safe for history, exports, sync, and agents.
func ScrubRequestSecrets(req domain.Request) domain.Request {
	req.Auth = ScrubAuthConfig(req.Auth)

	req.Headers = scrubKeyValues(req.Headers, true)
	req.QueryParams = scrubKeyValues(req.QueryParams, false)
	req.PathParams = scrubKeyValues(req.PathParams, false)
	req.Cookies = scrubKeyValues(req.Cookies, true)

	req.URL = ScrubURL(req.URL)
	req.ProxyURL = scrubProxyURL(req.ProxyURL)

	req.Body = scrubBody(req.Body, req.BodyFormat)
	req.GraphQL.Variables = scrubJSONText(req.GraphQL.Variables)
	req.FormData = scrubFormFields(req.FormData)

	return req
}

// ScrubURL removes a password embedded in the URL and redacts sensitively named query parameters.
func ScrubURL(raw string) string {
	out := urlUserinfo.ReplaceAllStringFunc(raw, func(m string) string {
		parts := urlUserinfo.FindStringSubmatch(m)
		if len(parts) == 3 && templateOnly.MatchString(parts[2]) {
			return m
		}

		return parts[1] + ":" + Placeholder + "@"
	})

	base, query, hasQuery := strings.Cut(out, "?")
	if !hasQuery {
		return out
	}

	query, fragment, hasFragment := strings.Cut(query, "#")

	return base + "?" + scrubQueryString(query) + fragmentSuffix(fragment, hasFragment)
}

func fragmentSuffix(fragment string, present bool) string {
	if !present {
		return ""
	}

	return "#" + fragment
}

func scrubQueryString(query string) string {
	pairs := strings.Split(query, "&")

	for i, pair := range pairs {
		name, value, hasValue := strings.Cut(pair, "=")
		if !hasValue || value == "" || templateOnly.MatchString(value) {
			continue
		}

		if IsSensitiveName(decodeQueryText(name)) {
			pairs[i] = name + "=" + Placeholder
		}
	}

	return strings.Join(pairs, "&")
}

func decodeQueryText(s string) string {
	if decoded, err := url.QueryUnescape(s); err == nil {
		return decoded
	}

	return s
}

func scrubProxyURL(raw string) string {
	return urlUserinfo.ReplaceAllString(raw, "${1}:"+Placeholder+"@")
}

// ScrubResponseBody redacts sensitively named string values inside a JSON response body.
func ScrubResponseBody(body string) string {
	return scrubJSONText(body)
}

// KnownSecrets round-trips value through JSON and replaces every occurrence of any known secret
// string (longest first, including JSON-escaped forms).
func KnownSecrets(value any, secrets []string) any {
	filtered := make([]string, 0, len(secrets))
	seen := make(map[string]bool, len(secrets))
	for _, s := range secrets {
		if len(s) < minKnownSecretLen || seen[s] {
			continue
		}
		seen[s] = true
		filtered = append(filtered, s)
	}

	if len(filtered) == 0 {
		return value
	}

	sort.Slice(filtered, func(i, j int) bool { return len(filtered[i]) > len(filtered[j]) })

	raw, err := json.Marshal(value)
	if err != nil {
		return value
	}

	text := string(raw)
	for _, secret := range filtered {
		text = strings.ReplaceAll(text, secret, Placeholder)

		if esc, err := json.Marshal(secret); err == nil && len(esc) > 2 {
			text = strings.ReplaceAll(text, string(esc[1:len(esc)-1]), Placeholder)
		}
	}

	var out any
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		return value
	}

	return out
}

func scrubBody(body string, format domain.BodyFormat) string {
	if strings.TrimSpace(body) == "" {
		return body
	}

	switch format {
	case domain.BodyJSON, domain.BodyGraphQL:
		return scrubJSONText(body)
	case domain.BodyURLEncoded:
		return scrubQueryString(body)
	case domain.BodyRaw:
		if json.Valid([]byte(body)) {
			return scrubJSONText(body)
		}
	}

	return body
}

func scrubJSONText(text string) string {
	if strings.TrimSpace(text) == "" || !json.Valid([]byte(text)) {
		return text
	}

	var doc any
	if err := json.Unmarshal([]byte(text), &doc); err != nil {
		return text
	}

	out, err := json.MarshalIndent(scrubJSONValue(doc, 0), "", "  ")
	if err != nil {
		return text
	}

	return string(out)
}

func scrubJSONValue(v any, depth int) any {
	if depth > maxScrubDepth {
		return v
	}

	switch typed := v.(type) {
	case map[string]any:
		for key, val := range typed {
			if str, isString := val.(string); isString && IsSensitiveName(key) && str != "" && !templateOnly.MatchString(str) {
				typed[key] = Placeholder
				continue
			}

			typed[key] = scrubJSONValue(val, depth+1)
		}

		return typed
	case []any:
		for i := range typed {
			typed[i] = scrubJSONValue(typed[i], depth+1)
		}

		return typed
	}

	return v
}

func scrubFormFields(fields []domain.MultipartField) []domain.MultipartField {
	if len(fields) == 0 {
		return nil
	}

	clean := make([]domain.MultipartField, len(fields))
	copy(clean, fields)

	for i := range clean {
		if clean[i].FieldType != "file" && IsSensitiveName(clean[i].Key) && clean[i].Value != "" && !templateOnly.MatchString(clean[i].Value) {
			clean[i].Value = Placeholder
		}
	}

	return clean
}

func scrubKeyValues(items []domain.KeyValue, headerLike bool) []domain.KeyValue {
	if len(items) == 0 {
		return nil
	}

	clean := make([]domain.KeyValue, len(items))
	copy(clean, items)

	for i := range clean {
		sensitiveName := IsSensitiveName(clean[i].Key)
		if headerLike {
			sensitiveName = IsSensitiveHeaderName(clean[i].Key)
		}

		if (clean[i].IsSecret || sensitiveName) && clean[i].Value != "" && !templateOnly.MatchString(clean[i].Value) {
			clean[i].Value = Placeholder
		}
	}

	return clean
}
