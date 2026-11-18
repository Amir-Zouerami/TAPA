package scripting_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestGojaRunner_PreAndPostScripts(t *testing.T) {
	runner := scripting.NewGojaRunner()
	ctx := context.Background()

	updates, logs, err := runner.RunPreRequest(ctx, `
		console.log("preparing request");
		Tapa.env.set("authToken", "secret-123");
	`, domain.Request{Method: domain.MethodGET, URL: "https://example.com"}, map[string]string{})
	require.NoError(t, err)
	assert.Equal(t, []string{"preparing request"}, logs)
	assert.Equal(t, "secret-123", updates["authToken"])

	out := runner.RunTestScript(ctx, `
		const data = Tapa.response.json();
		Tapa.test("status is 200", () => {
			Tapa.expect(Tapa.response.status).toBe(200);
		});
		Tapa.test("user id matches", () => {
			Tapa.expect(data.id).toBe(99);
		});
		Tapa.test("intentional failure", () => {
			Tapa.expect(Tapa.response.status).toBe(404);
		});
		Tapa.test("zero is falsy", () => {
			Tapa.expect(0).toBeTruthy();
		});
	`, domain.ExecutionResult{
		StatusCode: 200,
		Body:       `{"id": 99, "name": "TAPA"}`,
		Timing:     domain.TimingWaterfall{TotalMs: 12.4},
	}, map[string]string{})

	require.Empty(t, out.ScriptError)
	require.Len(t, out.Assertions, 4)
	assert.True(t, out.Assertions[0].Passed)
	assert.True(t, out.Assertions[1].Passed)
	assert.False(t, out.Assertions[2].Passed)
	assert.False(t, out.Assertions[3].Passed)
}

func TestGojaRunner_NilTestCallbackAndTimeout(t *testing.T) {
	runner := scripting.NewGojaRunner()
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	out := runner.RunTestScript(ctx, `
		Tapa.test("missing callback");
		Tapa.test("infinite loop", () => { while (true) {} });
		while (true) {}
	`, domain.ExecutionResult{StatusCode: 200}, map[string]string{})

	require.GreaterOrEqual(t, len(out.Assertions), 2)
	assert.False(t, out.Assertions[0].Passed)
	assert.False(t, out.Assertions[1].Passed)
	assert.NotEmpty(t, out.ScriptError)
}

func fastRunner() *scripting.GojaRunner {
	return scripting.NewGojaRunnerWithLimits(scripting.Limits{
		MaxDuration:     300 * time.Millisecond,
		HardAbortGrace:  300 * time.Millisecond,
		MaxHeapGrowthMB: 64,
	})
}

func TestGojaRunner_ConsoleFloodIsBounded(t *testing.T) {
	runner := scripting.NewGojaRunnerWithLimits(scripting.Limits{MaxLogEntries: 10, MaxDuration: time.Second})
	_, logs, err := runner.RunPreRequest(context.Background(), `for (var i=0;i<3000;i++) console.log("x"+i);`,
		domain.Request{}, nil)
	require.NoError(t, err)
	assert.LessOrEqual(t, len(logs), 11)
	assert.Equal(t, "[console output truncated]", logs[len(logs)-1])
}

func TestGojaRunner_RecursionAndScriptSizeLimits(t *testing.T) {
	runner := fastRunner()
	_, _, err := runner.RunPreRequest(context.Background(), `function f(){return f()+1} f();`, domain.Request{}, nil)
	require.Error(t, err)

	big := strings.Repeat("a=1;", 100*1024)
	_, _, err = runner.RunPreRequest(context.Background(), big, domain.Request{}, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "limit")
}

func TestGojaRunner_HugeStringRepeatRejected(t *testing.T) {
	out := fastRunner().RunTestScript(context.Background(), `'a'.repeat(1e9)`, domain.ExecutionResult{}, nil)
	assert.NotEmpty(t, out.ScriptError)
}

func TestGojaRunner_MemoryGrowthInterrupted(t *testing.T) {
	out := fastRunner().RunTestScript(context.Background(),
		`var a=[]; while(true){ a.push(new Array(10000).fill("xxxxxxxxxxxxxxxx")); }`,
		domain.ExecutionResult{}, nil)
	assert.NotEmpty(t, out.ScriptError)
}

func TestGojaRunner_CatastrophicRegexpIsAbandoned(t *testing.T) {
	runner := fastRunner()
	start := time.Now()
	out := runner.RunTestScript(context.Background(),
		`/(a+)+$/.test("`+strings.Repeat("a", 60)+`!")`, domain.ExecutionResult{}, nil)
	assert.NotEmpty(t, out.ScriptError)
	assert.Less(t, time.Since(start), 5*time.Second)
}

func TestGojaRunner_ExpectIsStrict(t *testing.T) {
	out := fastRunner().RunTestScript(context.Background(), `
		Tapa.test("string vs number", () => { Tapa.expect("1").toBe(1); });
		Tapa.test("int vs float", () => { Tapa.expect(2).toBe(2.0); });
		Tapa.test("deep", () => { Tapa.expect({a:[1,2]}).toEqual({a:[1,2]}); });
	`, domain.ExecutionResult{}, nil)
	require.Len(t, out.Assertions, 3)
	assert.False(t, out.Assertions[0].Passed)
	assert.True(t, out.Assertions[1].Passed)
	assert.True(t, out.Assertions[2].Passed)
}

func TestGojaRunner_MultiValuedHeadersJoined(t *testing.T) {
	out := fastRunner().RunTestScript(context.Background(), `console.log(Tapa.response.headers["set-cookie"])`,
		domain.ExecutionResult{Headers: []domain.KeyValue{{Key: "Set-Cookie", Value: "a=1"}, {Key: "Set-Cookie", Value: "b=2"}}}, nil)
	assert.Equal(t, []string{"a=1, b=2"}, out.ConsoleLogs)
}
