package scripting_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestPMScripts_AuthChainingAndAssertions(t *testing.T) {
	runner := scripting.NewGojaRunner()
	ctx := context.Background()

	// Pre-request script reading from pm.environment and setting a header via Tapa/pm.request.
	preRes, err := runner.RunPreRequestScript(ctx, `
		const tok = pm.environment.get("auth_token");
		pm.variables.set("used_token", tok);
		console.log("using", tok);
	`, domain.Request{Method: domain.MethodGET, URL: "https://example.test"}, map[string]string{"auth_token": "tok-123"})
	require.NoError(t, err)
	assert.Equal(t, "tok-123", preRes.EnvUpdates["used_token"])

	// Test script using pm.response.to.have.status, pm.test, pm.expect, and pm.environment.set.
	out := runner.RunTestScript(ctx, `
		pm.test("Status code is 200", function () {
			pm.response.to.have.status(200);
		});
		pm.test("Extracts token and checks JSON", function () {
			const data = pm.response.json();
			pm.expect(data.token).toBe("new-tok-999");
			pm.expect(pm.response.code).toBe(200);
			pm.expect(pm.response.status).toBe("OK");
			pm.environment.set("next_token", data.token);
		});
		pm.test("Failing status check reports error", function () {
			pm.response.to.have.status(201);
		});
	`, domain.ExecutionResult{
		StatusCode: 200,
		StatusText: "OK",
		Body:       `{"token":"new-tok-999"}`,
		Timing:     domain.TimingWaterfall{TotalMs: 42},
	}, map[string]string{})

	assert.Empty(t, out.ScriptError)
	require.Len(t, out.Assertions, 3)
	assert.True(t, out.Assertions[0].Passed)
	assert.True(t, out.Assertions[1].Passed)
	assert.False(t, out.Assertions[2].Passed)
	assert.Equal(t, "new-tok-999", out.EnvUpdates["next_token"])
}
