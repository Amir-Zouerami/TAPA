package mockserver

import (
	"net/http"
	"regexp"
	"sort"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// Segment specificity ranks: lower ranks are tried first.
const (
	rankLiteral = iota
	rankMixed   // a literal segment containing a {{var}} / {param} token, e.g. "file-{id}.json"
	rankParam   // a whole-segment parameter, e.g. ":id" or "{id}"
)

type mockRoute struct {
	reqID     string
	method    string
	pattern   string // normalised path, used for deterministic tie-breaking
	matcher   *regexp.Regexp
	ranks     []int // per-segment specificity
	literals  int   // number of literal characters, more means more specific
	exampleID string
	status    int
	headers   []domain.KeyValue
	body      string
}

// compileRoutes turns requests that have a saved example into routes. The first example of a
// request is used. Routes are ordered most-specific first so the first match wins: compared
// segment by segment, a literal beats a mixed segment beats a parameter; remaining ties go to the
// route with more literal characters, then to the pattern text and request id, so the order never
// depends on input order.
func compileRoutes(requests []domain.Request, examples []domain.RequestExample) []mockRoute {
	exByReq := make(map[string]domain.RequestExample)
	for _, ex := range examples {
		if _, exists := exByReq[ex.RequestID]; !exists {
			exByReq[ex.RequestID] = ex
		}
	}

	var routes []mockRoute
	for _, r := range requests {
		ex, ok := exByReq[r.ID]
		if !ok {
			continue
		}

		path := extractRoutePath(r.URL)
		re, ranks, literals, err := compilePath(path)
		if err != nil {
			continue
		}

		routes = append(routes, mockRoute{
			reqID:     r.ID,
			method:    strings.ToUpper(string(r.Method)),
			pattern:   path,
			matcher:   re,
			ranks:     ranks,
			literals:  literals,
			exampleID: ex.ID,
			status:    ex.StatusCode,
			headers:   ex.Headers,
			body:      ex.Body,
		})
	}

	sort.SliceStable(routes, func(i, j int) bool { return moreSpecific(routes[i], routes[j]) })

	return routes
}

func moreSpecific(a, b mockRoute) bool {
	for k := 0; k < len(a.ranks) && k < len(b.ranks); k++ {
		if a.ranks[k] != b.ranks[k] {
			return a.ranks[k] < b.ranks[k]
		}
	}

	if len(a.ranks) != len(b.ranks) {
		return len(a.ranks) > len(b.ranks)
	}

	if a.literals != b.literals {
		return a.literals > b.literals
	}

	if a.pattern != b.pattern {
		return a.pattern < b.pattern
	}

	return a.reqID < b.reqID
}

// findRoute returns the first route for the method and path. HEAD falls back to a GET route.
func findRoute(routes []mockRoute, method, path string) *mockRoute {
	for i := range routes {
		if routes[i].method == method && routes[i].matcher.MatchString(path) {
			return &routes[i]
		}
	}

	if method == http.MethodHead {
		return findRoute(routes, http.MethodGet, path)
	}

	return nil
}

// pathExists reports whether any route, for any method, matches the path.
func pathExists(routes []mockRoute, path string) bool {
	for i := range routes {
		if routes[i].matcher.MatchString(path) {
			return true
		}
	}

	return false
}

var (
	leadingVarRe = regexp.MustCompile(`^\{\{[^}]+\}\}`)
	hostPortRe   = regexp.MustCompile(`^[A-Za-z0-9.-]+:[0-9]+$|^\[[0-9A-Fa-f:]+\](:[0-9]+)?$`)
	paramNameRe  = regexp.MustCompile(`^:[A-Za-z0-9_]+$`)
	tokenRe      = regexp.MustCompile(`\{\{[^}]+\}\}|\{[^/{}]+\}`)
)

// extractRoutePath reduces a request URL (absolute, scheme-less "host:port/path", or
// "{{baseUrl}}/path") to its path pattern without query or fragment.
func extractRoutePath(rawURL string) string {
	cleaned := strings.TrimSpace(rawURL)

	// Drop query/fragment first so "://" inside a query value is not mistaken for the scheme separator.
	if q := strings.IndexAny(cleaned, "?#"); q != -1 {
		cleaned = cleaned[:q]
	}

	switch {
	case strings.Contains(cleaned, "://"):
		rest := cleaned[strings.Index(cleaned, "://")+3:]
		if slash := strings.Index(rest, "/"); slash != -1 {
			cleaned = rest[slash:]
		} else {
			cleaned = "/"
		}
	default:
		cleaned = leadingVarRe.ReplaceAllString(cleaned, "")
		cleaned = stripSchemelessHost(cleaned)
	}

	if !strings.HasPrefix(cleaned, "/") {
		cleaned = "/" + cleaned
	}

	return cleaned
}

// stripSchemelessHost removes a leading "host", "host:port" or "[v6]:port" segment from a URL that
// has no scheme, e.g. "localhost:3000/users" becomes "/users".
func stripSchemelessHost(p string) string {
	if strings.HasPrefix(p, "/") || p == "" {
		return p
	}

	first, rest, hasPath := strings.Cut(p, "/")
	if !looksLikeHost(first) {
		return p
	}

	if !hasPath {
		return "/"
	}

	return "/" + rest
}

func looksLikeHost(segment string) bool {
	if strings.ContainsAny(segment, "{}") || paramNameRe.MatchString(segment) {
		return false
	}

	return segment == "localhost" || hostPortRe.MatchString(segment) || strings.Contains(segment, ".")
}

// compilePath builds the matcher for a path pattern. Parameters are recognised per segment only:
// a whole ":name" segment, or "{name}" / "{{var}}" tokens anywhere inside a segment. A colon inside
// a segment ("/v1/users:search") stays literal. An optional trailing slash is accepted.
func compilePath(path string) (re *regexp.Regexp, ranks []int, literals int, err error) {
	if path == "/" {
		re, err = regexp.Compile(`^/$`)
		return re, nil, 0, err
	}

	var sb strings.Builder
	sb.WriteString("^")

	segments := strings.Split(strings.TrimPrefix(path, "/"), "/")
	trailingEmpty := len(segments) > 1 && segments[len(segments)-1] == ""
	if trailingEmpty {
		segments = segments[:len(segments)-1]
	}

	for _, seg := range segments {
		sb.WriteString("/")

		expr, rank, lit := compileSegment(seg)
		sb.WriteString(expr)

		ranks = append(ranks, rank)
		literals += lit
	}

	sb.WriteString(`/?$`)

	re, err = regexp.Compile(sb.String())

	return re, ranks, literals, err
}

func compileSegment(seg string) (expr string, rank int, literals int) {
	if paramNameRe.MatchString(seg) {
		return "[^/]+", rankParam, 0
	}

	locs := tokenRe.FindAllStringIndex(seg, -1)
	if len(locs) == 0 {
		return regexp.QuoteMeta(seg), rankLiteral, len(seg)
	}

	var sb strings.Builder
	last := 0

	for _, loc := range locs {
		literal := seg[last:loc[0]]
		sb.WriteString(regexp.QuoteMeta(literal))
		sb.WriteString("[^/]+")

		literals += len(literal)
		last = loc[1]
	}

	tail := seg[last:]
	sb.WriteString(regexp.QuoteMeta(tail))
	literals += len(tail)

	if literals == 0 {
		return sb.String(), rankParam, 0
	}

	return sb.String(), rankMixed, literals
}
