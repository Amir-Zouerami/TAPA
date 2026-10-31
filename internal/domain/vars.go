package domain

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"sync/atomic"
	"time"
)

var templateTokenRe = regexp.MustCompile(`\{\{\s*([^}]+?)\s*\}\}`)

// VariableScope orders precedence from lowest to highest.
type VariableScope struct {
	Global      map[string]string
	Collection  map[string]string
	Environment map[string]string
	Local       map[string]string

	// Secret marks variables whose value came from a secret source, keyed "<scope>:<name>" using the
	// scope names reported by LookupVariable. It lets previews and redaction treat them differently.
	Secret map[string]bool
}

// ResolvedVariable records the resolved value and which scope supplied it.
type ResolvedVariable struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	Scope string `json:"scope"` // "local", "environment", "collection", "global", "builtin", "unresolved"
	Found bool   `json:"found"`

	// IsSecret tells the UI to mask the value.
	IsSecret bool `json:"isSecret,omitempty"`
}

// Variable scope names reported in ResolvedVariable.Scope.
const (
	ScopeLocal       = "local"
	ScopeEnvironment = "environment"
	ScopeCollection  = "collection"
	ScopeGlobal      = "global"
	ScopeBuiltin     = "builtin"
	ScopeUnresolved  = "unresolved"
)

// LookupVariable resolves a single variable name using precedence:
// Local > Environment > Collection > Global > Built-in Generator.
func LookupVariable(name string, scopes VariableScope) ResolvedVariable {
	tiers := []struct {
		scope string
		vars  map[string]string
	}{
		{ScopeLocal, scopes.Local},
		{ScopeEnvironment, scopes.Environment},
		{ScopeCollection, scopes.Collection},
		{ScopeGlobal, scopes.Global},
	}

	for _, tier := range tiers {
		if val, ok := tier.vars[name]; ok {
			return ResolvedVariable{
				Name:     name,
				Value:    val,
				Scope:    tier.scope,
				Found:    true,
				IsSecret: scopes.Secret[tier.scope+":"+name],
			}
		}
	}

	if val, ok := evalBuiltInGenerator(name); ok {
		return ResolvedVariable{Name: name, Value: val, Scope: ScopeBuiltin, Found: true}
	}

	return ResolvedVariable{Name: name, Scope: ScopeUnresolved}
}

// ResolveTemplate substitutes all {{variable}} tokens in input and returns
// the resolved string plus a list of any unresolved variable names. Resolution is single-pass:
// a substituted value is never scanned for further {{tokens}}, so variables cannot chain.
func ResolveTemplate(input string, scopes VariableScope) (string, []string) {
	if !strings.Contains(input, "{{") {
		return input, nil
	}

	var unresolved []string
	seenUnresolved := make(map[string]struct{})

	resolved := templateTokenRe.ReplaceAllStringFunc(input, func(match string) string {
		parts := templateTokenRe.FindStringSubmatch(match)
		if len(parts) < 2 {
			return match
		}

		name := strings.TrimSpace(parts[1])
		res := LookupVariable(name, scopes)
		if !res.Found {
			if _, seen := seenUnresolved[name]; !seen {
				seenUnresolved[name] = struct{}{}
				unresolved = append(unresolved, name)
			}

			return match
		}

		return res.Value
	})

	return resolved, unresolved
}

// InspectTemplateVariables returns resolution metadata for every {{variable}} token in input.
func InspectTemplateVariables(input string, scopes VariableScope) []ResolvedVariable {
	matches := templateTokenRe.FindAllStringSubmatch(input, -1)
	if len(matches) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(matches))
	out := make([]ResolvedVariable, 0, len(matches))
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}

		name := strings.TrimSpace(m[1])
		if _, ok := seen[name]; ok {
			continue
		}

		seen[name] = struct{}{}
		out = append(out, LookupVariable(name, scopes))
	}

	return out
}

// GeneratorProvider resolves built-in generators that live outside the domain, such as
// {{$faker.person.fullName}}. It reports false when it does not know the name.
type GeneratorProvider func(name string) (string, bool)

var generatorProvider atomic.Pointer[GeneratorProvider]

// SetGeneratorProvider installs the provider consulted for names the domain does not know. The
// domain stays free of heavy dependencies while the host decides which generators exist.
func SetGeneratorProvider(p GeneratorProvider) {
	if p == nil {
		generatorProvider.Store(nil)

		return
	}

	generatorProvider.Store(&p)
}

func evalBuiltInGenerator(name string) (string, bool) {
	switch name {
	case "$uuid":
		return randomUUIDv4(), true
	case "$timestamp":
		return fmt.Sprintf("%d", time.Now().Unix()), true
	case "$isoTimestamp":
		return time.Now().UTC().Format(time.RFC3339), true
	case "$randomInt":
		return mustRandInt(100000).String(), true
	case "$randomEmail":
		return fmt.Sprintf("user.%s@example.com", mustRandInt(999999).String()), true
	default:
		if p := generatorProvider.Load(); p != nil {
			return (*p)(name)
		}

		return "", false
	}
}

func randomUUIDv4() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Sprintf("domain: system randomness unavailable: %v", err))
	}

	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// mustRandInt returns a uniform value in [0, limit). A failing system RNG is unrecoverable, and
// silently returning fixed "random" values would be worse than stopping.
func mustRandInt(limit int64) *big.Int {
	n, err := rand.Int(rand.Reader, big.NewInt(limit))
	if err != nil {
		panic(fmt.Sprintf("domain: system randomness unavailable: %v", err))
	}

	return n
}
