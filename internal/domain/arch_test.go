package domain_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func listImports(t *testing.T, pkg string) []string {
	t.Helper()

	out, err := exec.Command("go", "list", "-f", "{{join .Imports \"\\n\"}}", pkg).Output()
	require.NoError(t, err)

	var imports []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			imports = append(imports, trimmed)
		}
	}

	return imports
}

func TestLayerImportBoundaries(t *testing.T) {
	const prefix = "github.com/Amir-Zouerami/TAPA/internal/"

	for _, imp := range listImports(t, prefix+"domain") {
		assert.False(t, strings.HasPrefix(imp, prefix+"adapters/"), "domain must not import adapter %s", imp)
		assert.False(t, strings.HasPrefix(imp, prefix+"services"), "domain must not import services %s", imp)
		assert.False(t, strings.HasPrefix(imp, prefix+"commands"), "domain must not import commands %s", imp)
	}

	for _, imp := range listImports(t, prefix+"redact") {
		assert.False(t, strings.HasPrefix(imp, prefix+"adapters/"), "redact must not import adapter %s", imp)
		assert.False(t, strings.HasPrefix(imp, prefix+"services"), "redact must not import services %s", imp)
	}

	for _, imp := range listImports(t, prefix+"commands") {
		assert.False(t, strings.HasPrefix(imp, prefix+"adapters/"), "commands must not import adapter %s", imp)
	}
}
