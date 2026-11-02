package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestResolveTemplate_PrecedenceAndBuiltIns(t *testing.T) {
	scopes := domain.VariableScope{
		Global:      map[string]string{"host": "global.api", "token": "g-tok"},
		Collection:  map[string]string{"host": "col.api"},
		Environment: map[string]string{"host": "env.api", "envOnly": "v1"},
		Local:       map[string]string{"id": "42"},
	}

	resolved, unresolved := domain.ResolveTemplate("https://{{host}}/items/{{id}}?v={{envOnly}}&req={{$uuid}}&miss={{missing}}", scopes)
	assert.Contains(t, resolved, "https://env.api/items/42?v=v1&req=")
	assert.Contains(t, resolved, "miss={{missing}}")
	require.Equal(t, []string{"missing"}, unresolved)
}
