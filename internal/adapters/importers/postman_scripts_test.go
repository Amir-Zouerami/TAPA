package importers_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/importers"
)

func TestPostmanV21_ScriptsRoundTripAndInheritance(t *testing.T) {
	raw := `{
		"info": {"name": "Scripts Col"},
		"event": [{"listen": "prerequest", "script": {"exec": ["console.log('col-pre');"]}}],
		"item": [{
			"name": "Auth Folder",
			"event": [{"listen": "test", "script": {"exec": ["console.log('fld-test');"]}}],
			"item": [{
				"name": "Login",
				"event": [
					{"listen": "prerequest", "script": {"exec": ["pm.variables.set('a','1');"]}},
					{"listen": "test", "script": {"exec": ["pm.test('ok', () => pm.response.to.have.status(200));"]}}
				],
				"request": {"method": "POST", "url": "https://api.test/login"}
			}]
		}]
	}`

	col, folders, reqs, err := importers.ParsePostmanV21([]byte(raw))
	require.NoError(t, err)
	require.Len(t, reqs, 1)
	assert.Contains(t, reqs[0].PreRequestScript, "col-pre")
	assert.Contains(t, reqs[0].PreRequestScript, "pm.variables.set")
	assert.Contains(t, reqs[0].TestScript, "fld-test")
	assert.Contains(t, reqs[0].TestScript, "pm.response.to.have.status(200)")

	exported, err := importers.ExportPostmanV21(col, folders, reqs)
	require.NoError(t, err)
	assert.Contains(t, exported, `"listen": "prerequest"`)
	assert.Contains(t, exported, `"listen": "test"`)
	assert.Contains(t, exported, "pm.response.to.have.status(200)")
}
