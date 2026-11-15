package httpx

import (
	"encoding/json"
	"regexp"
	"sort"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

var templateNameRe = regexp.MustCompile(`\{\{\s*([^}]+?)\s*\}\}`)

// templateNames returns every distinct {{name}} token used anywhere in the request. The request
// is walked through its JSON form, which keeps the list complete as fields are added.
func templateNames(req domain.Request) []string {
	raw, err := json.Marshal(req)
	if err != nil {
		return nil
	}

	seen := make(map[string]struct{})
	for _, m := range templateNameRe.FindAllStringSubmatch(string(raw), -1) {
		seen[strings.TrimSpace(m[1])] = struct{}{}
	}

	names := make([]string, 0, len(seen))
	for n := range seen {
		names = append(names, n)
	}

	sort.Strings(names)

	return names
}

// UnresolvedVariables lists the {{variables}} used by req that no scope (and no built-in
// generator) defines. Execute sends such tokens literally, so callers can use this for a
// pre-flight warning.
func UnresolvedVariables(req domain.Request, scopes domain.VariableScope) []string {
	var missing []string
	for _, name := range templateNames(req) {
		if !domain.LookupVariable(name, scopes).Found {
			missing = append(missing, name)
		}
	}

	return missing
}

// freezeBuiltins evaluates each built-in generator ({{$uuid}}, {{$timestamp}}, ...) used by req
// exactly once and returns a scope that pins the results, so the URL, headers and body of one
// execution all see the same value.
func freezeBuiltins(req domain.Request, scopes domain.VariableScope) domain.VariableScope {
	var pinned map[string]string

	for _, name := range templateNames(req) {
		if !strings.HasPrefix(name, "$") {
			continue
		}

		lookup := domain.LookupVariable(name, scopes)
		if !lookup.Found || lookup.Scope != domain.ScopeBuiltin {
			continue
		}

		if pinned == nil {
			pinned = make(map[string]string)
		}

		pinned[name] = lookup.Value
	}

	if pinned == nil {
		return scopes
	}

	local := make(map[string]string, len(scopes.Local)+len(pinned))
	for k, v := range scopes.Local {
		local[k] = v
	}

	for k, v := range pinned {
		local[k] = v
	}

	scopes.Local = local
	return scopes
}
