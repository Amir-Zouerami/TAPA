// Package architecture holds the import-boundary test for the layered design: domain at the
// centre, ports around it, services using only ports, and adapters plugged in by the
// composition root.
package architecture

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

const modulePrefix = "github.com/Amir-Zouerami/TAPA/internal/"

// allowed lists, per package directory (relative to internal/), the internal packages its
// non-test files may import. Anything not listed for a package is a violation. A trailing "/*"
// allows every package below that directory.
var allowed = map[string][]string{
	"domain":     {},
	"ports":      {"domain"},
	"redact":     {"domain"},
	"events":     {"domain", "ports"},
	"agents":     {"domain", "events", "ports"},
	"services":   {"domain", "ports", "redact"},
	"commands":   {"domain", "ports", "redact", "services"},
	"mcp":        {"agents", "commands", "domain", "redact"},
	"ipc":        {"agents", "commands", "redact"},
	"wiring":     {"adapters/*", "services"},
	"adapters/*": {"domain", "ports", "redact", "adapters/*"},
}

func matches(rule, pkg string) bool {
	if strings.HasSuffix(rule, "/*") {
		return strings.HasPrefix(pkg, strings.TrimSuffix(rule, "*"))
	}

	return rule == pkg
}

func rulesFor(pkg string) ([]string, bool) {
	if rules, ok := allowed[pkg]; ok {
		return rules, true
	}

	for key, rules := range allowed {
		if strings.HasSuffix(key, "/*") && matches(key, pkg) {
			return rules, true
		}
	}

	return nil, false
}

func TestImportBoundaries(t *testing.T) {
	root := ".."
	var violations []string

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}

		pkg, perr := filepath.Rel(root, filepath.Dir(path))
		if perr != nil {
			return perr
		}

		pkg = filepath.ToSlash(pkg)
		rules, ok := rulesFor(pkg)
		if !ok {
			return nil
		}

		file, perr := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if perr != nil {
			return perr
		}

		for _, imp := range file.Imports {
			target := strings.Trim(imp.Path.Value, `"`)
			if !strings.HasPrefix(target, modulePrefix) {
				continue
			}

			rel := strings.TrimPrefix(target, modulePrefix)
			if rel == pkg {
				continue
			}

			permitted := false
			for _, rule := range rules {
				if matches(rule, rel) {
					permitted = true
					break
				}
			}

			if !permitted {
				violations = append(violations, pkg+" imports "+rel+" ("+filepath.Base(path)+")")
			}
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	sort.Strings(violations)

	if len(violations) > 0 {
		t.Fatalf("layer violations:\n  %s", strings.Join(violations, "\n  "))
	}

}
