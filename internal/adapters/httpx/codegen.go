package httpx

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// snippet is the resolved, language-neutral view of a request that the generators render.
type snippet struct {
	method  string
	url     string
	headers map[string]string // canonical header names
	keys    []string          // sorted header names
	body    string
	notes   []string // things the snippet cannot express (digest/SigV4 signing, file uploads)
}

// GenerateCodeSnippet renders a TAPA Request into a copy-ready snippet for the requested target language.
// Supported targets: curl, fetch, axios, go, csharp, python, rust.
//
// Digest and AWS SigV4 auth need a server challenge or a time-based signature, so they are
// described in a leading comment instead of being reproduced. Multipart and binary bodies are
// emitted as placeholders for the files.
func GenerateCodeSnippet(target string, req domain.Request, scopes domain.VariableScope) (string, error) {
	s := newSnippet(req, freezeBuiltins(req, scopes))

	switch strings.ToLower(target) {
	case "curl":
		return s.curl(), nil
	case "fetch":
		return s.fetch(), nil
	case "axios":
		return s.axios(), nil
	case "go":
		return s.goCode(), nil
	case "csharp":
		return s.csharp(), nil
	case "python":
		return s.python(), nil
	case "rust":
		return s.rust(), nil
	default:
		return "", fmt.Errorf("unsupported codegen target %q", target)
	}
}

func newSnippet(req domain.Request, scopes domain.VariableScope) *snippet {
	resolvedURL, err := buildResolvedURL(req, scopes)
	if err != nil {
		resolvedURL = req.URL
	}

	method := strings.ToUpper(strings.TrimSpace(string(req.Method)))
	if method == "" {
		method = "GET"
	}

	s := &snippet{method: method, url: resolvedURL, headers: make(map[string]string)}

	for _, h := range req.Headers {
		if h.Enabled && strings.TrimSpace(h.Key) != "" {
			k, _ := domain.ResolveTemplate(h.Key, scopes)
			v, _ := domain.ResolveTemplate(h.Value, scopes)
			s.headers[http.CanonicalHeaderKey(strings.TrimSpace(k))] = v
		}
	}

	s.applyAuth(req.Auth, scopes)

	if cookies := cookieHeader(req, scopes); cookies != "" {
		s.headers["Cookie"] = cookies
	}

	s.applyBody(req, scopes)

	s.keys = make([]string, 0, len(s.headers))
	for k := range s.headers {
		s.keys = append(s.keys, k)
	}

	sort.Strings(s.keys)

	return s
}

func (s *snippet) applyAuth(auth domain.AuthConfig, scopes domain.VariableScope) {
	switch auth.Type {
	case domain.AuthBearer:
		if auth.BearerToken != "" {
			tok, _ := domain.ResolveTemplate(auth.BearerToken, scopes)
			s.headers["Authorization"] = "Bearer " + tok
		}

	case domain.AuthOAuth2:
		if auth.OAuth2Token != "" {
			tok, _ := domain.ResolveTemplate(auth.OAuth2Token, scopes)
			s.headers["Authorization"] = "Bearer " + tok
		} else if auth.OAuth2TokenURL != "" {
			s.notes = append(s.notes, "Authorization: obtain an OAuth2 client-credentials token from the token URL first")
		}

	case domain.AuthBasic:
		user, _ := domain.ResolveTemplate(auth.BasicUsername, scopes)
		pass, _ := domain.ResolveTemplate(auth.BasicPassword, scopes)
		s.headers["Authorization"] = "Basic " + base64.StdEncoding.EncodeToString([]byte(user+":"+pass))

	case domain.AuthAPIKey:
		name, _ := domain.ResolveTemplate(auth.APIKeyName, scopes)
		val, _ := domain.ResolveTemplate(auth.APIKeyValue, scopes)
		if name == "" {
			return
		}

		if auth.APIKeyIn == "query" {
			if i := strings.IndexByte(s.url, '#'); i >= 0 {
				s.url = s.url[:i]
			}

			rawURL, rawQuery, _ := strings.Cut(s.url, "?")
			s.url = rawURL + "?" + setQueryParam(rawQuery, name, val)
		} else {
			s.headers[http.CanonicalHeaderKey(name)] = val
		}

	case domain.AuthDigest:
		s.notes = append(s.notes, "Digest auth: answer the server's 401 challenge with the configured username and password")

	case domain.AuthAWSSigV4:
		s.notes = append(s.notes, "AWS SigV4: sign this request with your AWS credentials, region and service")
	}
}

func cookieHeader(req domain.Request, scopes domain.VariableScope) string {
	var pairs []string
	for _, c := range req.Cookies {
		if !c.Enabled || strings.TrimSpace(c.Key) == "" {
			continue
		}

		k, _ := domain.ResolveTemplate(c.Key, scopes)
		v, _ := domain.ResolveTemplate(c.Value, scopes)
		pairs = append(pairs, k+"="+v)
	}

	return strings.Join(pairs, "; ")
}

// applyBody fills the snippet body without touching the file system: file parts become placeholders.
func (s *snippet) applyBody(req domain.Request, scopes domain.VariableScope) {
	switch req.BodyFormat {
	case domain.BodyFormData:
		s.notes = append(s.notes, "multipart/form-data: attach your files and let the client set the boundary")
		return

	case domain.BodyBinary:
		s.notes = append(s.notes, "binary body: send the contents of "+req.BinaryFilePath)
		return
	}

	body, err := buildRequestBody(req, scopes)
	if err != nil {
		return
	}

	if body.contentType != "" && !hasHeader(s.headers, "Content-Type") {
		s.headers["Content-Type"] = body.contentType
	}

	s.body = string(body.bytes)
}

func hasHeader(h map[string]string, name string) bool {
	_, ok := h[http.CanonicalHeaderKey(name)]
	return ok
}

func (s *snippet) commentBlock(prefix string) string {
	var b strings.Builder
	for _, n := range s.notes {
		fmt.Fprintf(&b, "%s %s\n", prefix, n)
	}

	return b.String()
}

func (s *snippet) curl() string {
	var b strings.Builder
	b.WriteString(s.commentBlock("#"))

	fmt.Fprintf(&b, "curl -X %s %s", s.method, shellQuote(s.url))
	for _, k := range s.keys {
		fmt.Fprintf(&b, " \\\n  -H %s", shellQuote(k+": "+s.headers[k]))
	}

	if s.body != "" {
		// --data-raw: plain -d would treat a body starting with @ as a file name.
		fmt.Fprintf(&b, " \\\n  --data-raw %s", shellQuote(s.body))
	}

	return b.String()
}

func (s *snippet) fetch() string {
	var b strings.Builder
	b.WriteString(s.commentBlock("//"))

	fmt.Fprintf(&b, "const response = await fetch(%s, {\n  method: %s,\n", jsonString(s.url), jsonString(s.method))
	if len(s.keys) > 0 {
		fmt.Fprintf(&b, "  headers: {\n%s\n  },\n", s.headerLines("    ", jsonString, ": "))
	}

	if s.body != "" {
		fmt.Fprintf(&b, "  body: %s,\n", jsonString(s.body))
	}

	b.WriteString("});\nconst data = await response.json();")

	return b.String()
}

func (s *snippet) axios() string {
	var b strings.Builder
	b.WriteString(s.commentBlock("//"))

	fmt.Fprintf(&b, "const { data } = await axios({\n  method: %s,\n  url: %s,\n", jsonString(strings.ToLower(s.method)), jsonString(s.url))
	if len(s.keys) > 0 {
		fmt.Fprintf(&b, "  headers: {\n%s\n  },\n", s.headerLines("    ", jsonString, ": "))
	}

	if s.body != "" {
		fmt.Fprintf(&b, "  data: %s,\n", jsonString(s.body))
	}

	b.WriteString("});")

	return b.String()
}

func (s *snippet) goCode() string {
	var b strings.Builder
	b.WriteString(s.commentBlock("//"))

	if s.body != "" {
		b.WriteString("package main\n\nimport (\n\t\"net/http\"\n\t\"strings\"\n)\n\nfunc main() {\n")
		fmt.Fprintf(&b, "\tbody := strings.NewReader(%q)\n", s.body)
		fmt.Fprintf(&b, "\treq, _ := http.NewRequest(%q, %q, body)\n", s.method, s.url)
	} else {
		b.WriteString("package main\n\nimport \"net/http\"\n\nfunc main() {\n")
		fmt.Fprintf(&b, "\treq, _ := http.NewRequest(%q, %q, nil)\n", s.method, s.url)
	}

	for _, k := range s.keys {
		fmt.Fprintf(&b, "\treq.Header.Set(%q, %q)\n", k, s.headers[k])
	}

	b.WriteString("\tresp, _ := http.DefaultClient.Do(req)\n\tdefer resp.Body.Close()\n}")

	return b.String()
}

func (s *snippet) csharp() string {
	var b strings.Builder
	b.WriteString(s.commentBlock("//"))

	b.WriteString("using var client = new HttpClient();\n")
	fmt.Fprintf(&b, "using var request = new HttpRequestMessage(HttpMethod.%s, %s);\n", capitalizeFirst(s.method), jsonString(s.url))

	contentType := ""
	for _, k := range s.keys {
		if strings.EqualFold(k, "Content-Type") {
			// Content-Type is a content header in HttpClient and is silently dropped on request.Headers.
			contentType = s.headers[k]
			continue
		}

		fmt.Fprintf(&b, "request.Headers.TryAddWithoutValidation(%s, %s);\n", jsonString(k), jsonString(s.headers[k]))
	}

	if s.body != "" {
		if contentType == "" {
			contentType = "text/plain"
		}

		mediaType, _, _ := strings.Cut(contentType, ";")
		fmt.Fprintf(&b, "request.Content = new StringContent(%s, System.Text.Encoding.UTF8, %s);\n",
			jsonString(s.body), jsonString(strings.TrimSpace(mediaType)))
	}

	b.WriteString("using var response = await client.SendAsync(request);")

	return b.String()
}

func (s *snippet) python() string {
	var b strings.Builder
	b.WriteString(s.commentBlock("#"))

	b.WriteString("import requests\n\n")
	fmt.Fprintf(&b, "response = requests.request(\n    %s,\n    %s,\n", jsonString(s.method), jsonString(s.url))
	if len(s.keys) > 0 {
		fmt.Fprintf(&b, "    headers={\n%s\n    },\n", s.headerLines("        ", jsonString, ": "))
	}

	if s.body != "" {
		fmt.Fprintf(&b, "    data=%s,\n", jsonString(s.body))
	}

	b.WriteString(")\nprint(response.text)")

	return b.String()
}

func (s *snippet) rust() string {
	var b strings.Builder
	b.WriteString(s.commentBlock("//"))

	b.WriteString("let client = reqwest::Client::new();\n")
	fmt.Fprintf(&b, "let res = client\n    .request(reqwest::Method::from_bytes(b%s)?, %s)\n", rustString(s.method), rustString(s.url))
	for _, k := range s.keys {
		fmt.Fprintf(&b, "    .header(%s, %s)\n", rustString(k), rustString(s.headers[k]))
	}

	if s.body != "" {
		fmt.Fprintf(&b, "    .body(%s)\n", rustString(s.body))
	}

	b.WriteString("    .send()\n    .await?;")

	return b.String()
}

// headerLines renders `"Key": "value"` lines joined by ",\n" using the given string quoter.
func (s *snippet) headerLines(indent string, quote func(string) string, sep string) string {
	lines := make([]string, 0, len(s.keys))
	for _, k := range s.keys {
		lines = append(lines, indent+quote(k)+sep+quote(s.headers[k]))
	}

	return strings.Join(lines, ",\n")
}

// jsonString quotes s as a JSON string literal, which is also a valid JavaScript, Python and C#
// string literal (only the escapes \" \\ \/ \b \f \n \r \t and \uXXXX are produced).
func jsonString(s string) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)

	return strings.TrimSuffix(buf.String(), "\n")
}

// rustString quotes s as a Rust string literal (Rust has no \b, \f or \uXXXX escapes).
func rustString(s string) string {
	var b strings.Builder
	b.WriteByte('"')

	for _, r := range s {
		switch {
		case r == '"':
			b.WriteString(`\"`)
		case r == '\\':
			b.WriteString(`\\`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, `\u{%x}`, r)
		default:
			b.WriteRune(r)
		}
	}

	b.WriteByte('"')
	return b.String()
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func capitalizeFirst(s string) string {
	if s == "" {
		return "Get"
	}

	lower := strings.ToLower(s)
	return strings.ToUpper(lower[:1]) + lower[1:]
}
