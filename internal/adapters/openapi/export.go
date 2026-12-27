package openapi

import (
	"encoding/json"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

var (
	// colonPathParam matches Postman-style ":id" path segments.
	colonPathParam = regexp.MustCompile(`/:([A-Za-z0-9_]+)`)

	// braceParam matches "{id}" but not "{{variable}}".
	braceParam = regexp.MustCompile(`(?:^|[^{])\{([A-Za-z0-9_.-]+)\}(?:[^}]|$)`)

	// untemplatedHeaders are managed by the transport and described elsewhere in OpenAPI.
	untemplatedHeaders = map[string]bool{"content-type": true, "accept": true, "authorization": true, "content-length": true, "host": true}
)

// ExportCollectionOpenAPI31 serializes a TAPA Collection and its Requests to an OpenAPI 3.1 document.
// It declares path, query and header parameters, request bodies (with the saved body as the example),
// security schemes derived from each request's effective auth, servers, and deprecation. Secrets are
// never exported: auth is described structurally and sample values are scrubbed first.
func ExportCollectionOpenAPI31(col domain.Collection, requests []domain.Request) (string, error) {
	paths := make(map[string]map[string]any)
	schemes := make(map[string]any)
	servers := make(map[string]bool)
	usedIDs := make(map[string]int)
	usesQuery := false

	for _, original := range requests {
		if original.CollectionID != col.ID {
			continue
		}

		r := redact.ScrubRequestSecrets(original)
		path, origin := splitPath(r.URL)

		if origin != "" {
			servers[origin] = true
		}

		if paths[path] == nil {
			paths[path] = make(map[string]any)
		}

		method := strings.ToLower(string(r.Method))
		if r.Method == domain.MethodQUERY {
			usesQuery = true
		}

		op := map[string]any{
			"operationId": uniqueOperationID(r, method, path, usedIDs),
			"summary":     r.Name,
			"responses": map[string]any{
				"200": map[string]any{"description": "Successful response"},
			},
		}

		if r.Description != "" {
			op["description"] = r.Description
		}

		if strings.EqualFold(r.LifecycleStatus, "Deprecated") {
			op["deprecated"] = true
		}

		if params := operationParameters(r, path); len(params) > 0 {
			op["parameters"] = params
		}

		if body := requestBody(r); body != nil {
			op["requestBody"] = body
		}

		if name, scheme := securityScheme(r.Auth); name != "" {
			schemes[name] = scheme
			op["security"] = []any{map[string]any{name: []string{}}}
		}

		paths[path][method] = op
	}

	// The "query" operation only exists from OpenAPI 3.2, so a collection that uses it is
	// exported as 3.2 and everything else stays 3.1.
	version := "3.1.0"
	if usesQuery {
		version = "3.2.0"
	}

	doc := map[string]any{
		"openapi": version,
		"info": map[string]any{
			"title":       col.Name,
			"version":     "1.0.0",
			"description": col.Description,
		},
		"paths": paths,
	}

	if list := sortedServers(servers); len(list) > 0 {
		doc["servers"] = list
	}

	if len(schemes) > 0 {
		doc["components"] = map[string]any{"securitySchemes": schemes}
	}

	b, err := json.MarshalIndent(doc, "", "  ")

	return string(b), err
}

// splitPath returns the OpenAPI path template and the origin (scheme://host) when the URL is absolute.
// ":id" segments become "{id}"; {{variables}} at the start are treated as the server and dropped.
func splitPath(rawURL string) (path, origin string) {
	cleaned := strings.TrimSpace(rawURL)
	if q := strings.IndexAny(cleaned, "?#"); q != -1 {
		cleaned = cleaned[:q]
	}

	switch {
	case strings.Contains(cleaned, "://"):
		if u, err := url.Parse(cleaned); err == nil && u.Host != "" {
			origin = u.Scheme + "://" + u.Host
			cleaned = u.Path
		}

	case strings.HasPrefix(cleaned, "{{"):
		if end := strings.Index(cleaned, "}}"); end != -1 {
			cleaned = cleaned[end+2:]
		}
	}

	if !strings.HasPrefix(cleaned, "/") {
		cleaned = "/" + cleaned
	}

	return colonPathParam.ReplaceAllString(cleaned, "/{$1}"), origin
}

func uniqueOperationID(r domain.Request, method, path string, used map[string]int) string {
	base := strings.NewReplacer("{", "", "}", "", "/", "_", "-", "_", ".", "_").Replace(strings.Trim(path, "/"))
	id := method + "_" + base

	if strings.Trim(base, "_") == "" {
		id = method + "_root"
	}

	used[id]++
	if used[id] > 1 {
		id += "_" + strconv.Itoa(used[id])
	}

	return id
}

func operationParameters(r domain.Request, path string) []any {
	var params []any

	declared := make(map[string]bool)
	for _, m := range braceParam.FindAllStringSubmatch(" "+path+" ", -1) {
		declared[m[1]] = true
	}

	names := make([]string, 0, len(declared))
	for n := range declared {
		names = append(names, n)
	}
	sort.Strings(names)

	pathValues := make(map[string]string)
	for _, p := range r.PathParams {
		pathValues[p.Key] = p.Value
	}

	for _, n := range names {
		params = append(params, parameter(n, "path", true, pathValues[n], ""))
	}

	for _, q := range r.QueryParams {
		if q.Key != "" {
			params = append(params, parameter(q.Key, "query", false, q.Value, q.Description))
		}
	}

	for _, h := range r.Headers {
		if h.Key != "" && !untemplatedHeaders[strings.ToLower(h.Key)] {
			params = append(params, parameter(h.Key, "header", false, h.Value, h.Description))
		}
	}

	return params
}

func parameter(name, in string, required bool, example, description string) map[string]any {
	p := map[string]any{
		"name":     name,
		"in":       in,
		"required": required,
		"schema":   map[string]any{"type": "string"},
	}

	if example != "" && !strings.HasPrefix(example, "{{") {
		p["example"] = example
	}

	if description != "" {
		p["description"] = description
	}

	return p
}

func requestBody(r domain.Request) map[string]any {
	switch r.BodyFormat {
	case domain.BodyJSON, domain.BodyGraphQL:
		media := map[string]any{"schema": map[string]any{"type": "object"}}

		text := r.Body
		if r.BodyFormat == domain.BodyGraphQL {
			text = ""
			media = map[string]any{"schema": map[string]any{"type": "object", "properties": map[string]any{
				"query": map[string]any{"type": "string"}, "variables": map[string]any{"type": "object"},
			}}}
		}

		var parsed any
		if json.Unmarshal([]byte(text), &parsed) == nil && parsed != nil {
			media["example"] = parsed
		}

		return map[string]any{"content": map[string]any{"application/json": media}}

	case domain.BodyXML:
		return map[string]any{"content": map[string]any{"application/xml": map[string]any{
			"schema": map[string]any{"type": "string"}, "example": r.Body,
		}}}

	case domain.BodyRaw:
		return map[string]any{"content": map[string]any{"text/plain": map[string]any{
			"schema": map[string]any{"type": "string"}, "example": r.Body,
		}}}

	case domain.BodyURLEncoded, domain.BodyFormData:
		props := make(map[string]any)
		encoding := make(map[string]any)

		for _, f := range r.FormData {
			// A field that is switched off is not part of the request.
			if f.Key == "" || !f.Enabled {
				continue
			}

			prop := map[string]any{"type": "string"}
			if f.FieldType == "file" {
				prop["format"] = "binary"
			} else if f.Value != "" {
				prop["example"] = f.Value
			}

			if f.ContentType != "" && r.BodyFormat == domain.BodyFormData {
				encoding[f.Key] = map[string]any{"contentType": f.ContentType}
			}

			props[f.Key] = prop
		}

		contentType := "application/x-www-form-urlencoded"
		if r.BodyFormat == domain.BodyFormData {
			contentType = "multipart/form-data"
		}

		media := map[string]any{"schema": map[string]any{"type": "object", "properties": props}}
		if len(encoding) > 0 {
			media["encoding"] = encoding
		}

		return map[string]any{"content": map[string]any{contentType: media}}

	case domain.BodyBinary:
		return map[string]any{"content": map[string]any{"application/octet-stream": map[string]any{
			"schema": map[string]any{"type": "string", "format": "binary"},
		}}}
	}

	return nil
}

// securityScheme describes the request's auth as an OpenAPI security scheme; "" means none/inherited.
func securityScheme(a domain.AuthConfig) (string, map[string]any) {
	switch a.Type {
	case domain.AuthBearer, domain.AuthOAuth2:
		return "bearerAuth", map[string]any{"type": "http", "scheme": "bearer"}

	case domain.AuthBasic:
		return "basicAuth", map[string]any{"type": "http", "scheme": "basic"}

	case domain.AuthDigest:
		return "digestAuth", map[string]any{"type": "http", "scheme": "digest"}

	case domain.AuthAPIKey:
		in := a.APIKeyIn
		if in == "" {
			in = "header"
		}

		name := a.APIKeyName
		if name == "" {
			name = "X-API-Key"
		}

		return "apiKeyAuth", map[string]any{"type": "apiKey", "in": in, "name": name}
	}

	return "", nil
}

func sortedServers(set map[string]bool) []any {
	origins := make([]string, 0, len(set))
	for o := range set {
		origins = append(origins, o)
	}
	sort.Strings(origins)

	list := make([]any, 0, len(origins))
	for _, o := range origins {
		list = append(list, map[string]any{"url": o})
	}

	return list
}
