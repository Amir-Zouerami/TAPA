package scripting

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestExpectEngine_VitestMatchers(t *testing.T) {
	out := runTest(t, `
	  var r = Tapa.response.json();
	  Tapa.test('object matchers', () => {
	    Tapa.expect(r).toMatchObject({ user: { name: 'Ada' } });
	    Tapa.expect(r.items).toEqual([{ id: 1 }, { id: 2 }]);
	    Tapa.expect(r.items).toEqual(Tapa.expect.arrayContaining([{ id: 2 }]));
	    Tapa.expect(r.user).toEqual(Tapa.expect.objectContaining({ age: Tapa.expect.any(Number) }));
	    Tapa.expect(r.user.name).toEqual(Tapa.expect.stringContaining('d'));
	    Tapa.expect(r.user.name).toEqual(Tapa.expect.stringMatching(/^A/));
	    Tapa.expect(r.user.age).toEqual(Tapa.expect.anything());
	    Tapa.expect(r.user).toHaveProperty('tags.1', 'b');
	    Tapa.expect(r.user.tags).toContainEqual('a');
	    Tapa.expect(r.user.age).toBeTypeOf('number');
	    Tapa.expect(Number.NaN).toBeNaN();
	    Tapa.expect([]).toBeInstanceOf(Array);
	    Tapa.expect(() => { throw new Error('boom'); }).toThrow('boom');
	    Tapa.expect(() => {}).not.toThrow();
	    Tapa.expect([1, 2, 3]).toHaveLength(3);
	  });
	  Tapa.test('strict equality of types', () => { Tapa.expect({ a: undefined }).toStrictEqual({}); });
	`, `{"user":{"name":"Ada","tags":["a","b"],"age":36},"items":[{"id":1},{"id":2}]}`)

	require.Empty(t, out.ScriptError)
	require.Len(t, out.Assertions, 2)
	assert.True(t, out.Assertions[0].Passed, out.Assertions[0].Error)
	assert.False(t, out.Assertions[1].Passed, "toStrictEqual must see the undefined property")
}

func TestExpectEngine_FailureCarriesExpectedActualAndDiff(t *testing.T) {
	out := runTest(t, `
	  Tapa.test('deep compare', () => {
	    Tapa.expect({ id: 1, name: 'Ada', tags: ['a'] }).toEqual({ id: 1, name: 'Grace', tags: ['a'] });
	  });
	`, `{}`)

	require.Len(t, out.Assertions, 1)
	a := out.Assertions[0]
	assert.False(t, a.Passed)
	assert.Contains(t, a.Error, "to deeply equal")
	assert.Contains(t, a.Expected, "Grace")
	assert.Contains(t, a.Actual, "Ada")
	assert.Contains(t, a.Diff, "- Expected")
	assert.Contains(t, a.Diff, "+ Received")
	assert.Contains(t, a.Diff, `-   "name": "Grace",`)
	assert.Contains(t, a.Diff, `+   "name": "Ada",`)
	assert.NotContains(t, a.Diff, "\x1b[", "no terminal colour codes in the report")
}

func TestExpectEngine_AsyncTests(t *testing.T) {
	out := runTest(t, `
	  Tapa.test('resolves', async () => { await Tapa.expect(Promise.resolve(7)).resolves.toBe(7); });
	  Tapa.test('rejects', async () => { await Tapa.expect(Promise.reject(new Error('nope'))).rejects.toThrow('nope'); });
	  Tapa.test('async failure', async () => { await Tapa.expect(Promise.resolve(1)).resolves.toBe(2); });
	  Tapa.test('thrown in async', async () => { throw new TypeError('bad input'); });
	  Tapa.test('returns a promise', () => Promise.resolve());
	  Tapa.test('never settles', () => new Promise(() => {}));
	  Tapa.test('sync after async', () => { Tapa.expect(1).toBe(1); });
	`, `{}`)

	require.Empty(t, out.ScriptError)
	require.Len(t, out.Assertions, 7)

	passed := make([]bool, 7)
	for i, a := range out.Assertions {
		passed[i] = a.Passed
	}

	assert.Equal(t, []bool{true, true, false, false, true, false, true}, passed)
	assert.Contains(t, out.Assertions[2].Error, "to be 2")
	assert.Equal(t, "TypeError: bad input", out.Assertions[3].Error)
	assert.Contains(t, out.Assertions[5].Error, "never finished")
	assert.Equal(t, "resolves", out.Assertions[0].Name, "results keep the order the tests were written in")
}

func TestExpectEngine_ToMatchUsesSafeRegexAndJestSemantics(t *testing.T) {
	out := runTest(t, `
	  Tapa.test('regexp', () => { Tapa.expect('Ada Lovelace').toMatch(/^ada/i); });
	  Tapa.test('string is a substring, as in Jest', () => { Tapa.expect('a.c').toMatch('.'); Tapa.expect('abc').not.toMatch('x'); });
	  Tapa.test('lookahead is rejected, not run', () => { Tapa.expect('abc').toMatch(/a(?=b)/); });
	  Tapa.test('non-string actual', () => { Tapa.expect(5).toMatch(/5/); });
	`, `{}`)

	require.Len(t, out.Assertions, 4)
	assert.True(t, out.Assertions[0].Passed, out.Assertions[0].Error)
	assert.True(t, out.Assertions[1].Passed, out.Assertions[1].Error)
	assert.False(t, out.Assertions[2].Passed)
	assert.Contains(t, out.Assertions[2].Error, "safe regex engine")
	assert.False(t, out.Assertions[3].Passed)
	assert.Contains(t, out.Assertions[3].Error, "expects to receive a string")
}

func TestExpectEngine_HostileRegexCannotHangTheScript(t *testing.T) {
	start := time.Now()
	out := runTest(t, `
	  Tapa.test('catastrophic pattern', () => { Tapa.expect('aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa!').toMatch(/^(a+)+$/); });
	`, `{}`)

	require.Len(t, out.Assertions, 1)
	assert.False(t, out.Assertions[0].Passed)
	assert.Less(t, time.Since(start), 3*time.Second)
}

func TestExpectEngine_SchemaAndOneOf(t *testing.T) {
	out := runTest(t, `
	  Tapa.test('schema ok', () => { Tapa.expect({ id: 1 }).toMatchSchema({ type: 'object', required: ['id'] }); });
	  Tapa.test('schema fails', () => { Tapa.expect({ id: 'x' }).toMatchSchema({ type: 'object', properties: { id: { type: 'integer' } } }); });
	  Tapa.test('schema not', () => { Tapa.expect({ id: 1 }).not.toMatchSchema({ type: 'string' }); });
	  Tapa.test('one of', () => { Tapa.expect(200).toBeOneOf([200, 201]); Tapa.expect(404).not.toBeOneOf([200, 201]); });
	`, `{}`)

	require.Len(t, out.Assertions, 4)
	assert.True(t, out.Assertions[0].Passed, out.Assertions[0].Error)
	assert.False(t, out.Assertions[1].Passed)
	assert.Contains(t, out.Assertions[1].Error, "does not match the schema")
	assert.True(t, out.Assertions[2].Passed, out.Assertions[2].Error)
	assert.True(t, out.Assertions[3].Passed, out.Assertions[3].Error)
}

func TestExpectEngine_StaysInsideTheSandbox(t *testing.T) {
	out := runTest(t, `
	  Tapa.test('no host hand-over globals', () => {
	    Tapa.expect(typeof __tapaExpect).toBe('undefined');
	    Tapa.expect(typeof __describeFailure).toBe('undefined');
	    Tapa.expect(typeof __hostRegexTest).toBe('undefined');
	    Tapa.expect(typeof __hostSchemaProblems).toBe('undefined');
	    Tapa.expect(typeof process).toBe('undefined');
	    Tapa.expect(() => require('fs')).toThrow('not available');
	  });
	`, `{}`)

	require.Len(t, out.Assertions, 1)
	assert.True(t, out.Assertions[0].Passed, out.Assertions[0].Error)
}

func TestExpectEngine_RunawayTestIsStopped(t *testing.T) {
	runner := NewGojaRunnerWithLimits(Limits{MaxDuration: 300 * time.Millisecond, HardAbortGrace: 300 * time.Millisecond})

	start := time.Now()
	out := runner.RunTestScript(context.Background(), `
	  Tapa.test('loops', () => { while (true) {} });
	  Tapa.test('never reached', () => {});
	`, domain.ExecutionResult{}, nil)

	assert.NotEmpty(t, out.ScriptError)
	assert.Less(t, time.Since(start), 3*time.Second)
}

func TestExpectEngine_LongMessagesAreBounded(t *testing.T) {
	out := runTest(t, `
	  Tapa.test('huge', () => {
	    var big = {}; for (var i = 0; i < 3000; i++) big['key' + i] = 'value-' + i;
	    var other = {}; for (var j = 0; j < 3000; j++) other['key' + j] = 'other-' + j;
	    Tapa.expect(big).toEqual(other);
	  });
	`, `{}`)

	require.Len(t, out.Assertions, 1)
	a := out.Assertions[0]
	assert.False(t, a.Passed)

	for _, field := range []string{a.Error, a.Expected, a.Actual, a.Diff} {
		assert.LessOrEqual(t, len([]rune(field)), maxReportChars+1)
	}
}

func TestExpectEngine_ManyAssertionsStayFast(t *testing.T) {
	start := time.Now()
	out := runTest(t, `
	  Tapa.test('many', () => {
	    for (var i = 0; i < 200; i++) Tapa.expect({ a: i, b: [1, 2, 3] }).toEqual({ a: i, b: [1, 2, 3] });
	  });
	`, `{}`)

	require.Len(t, out.Assertions, 1)
	assert.True(t, out.Assertions[0].Passed, out.Assertions[0].Error)
	assert.Less(t, time.Since(start), 3*time.Second)
	assert.False(t, strings.Contains(out.ScriptError, "limit"))
}

// These are the exact forms the visual test builder writes (see frontend testBuilder.ts), so a
// change to either side that breaks the other is caught here.
func TestExpectEngine_RunsWhatTheTestBuilderWrites(t *testing.T) {
	res := domain.ExecutionResult{
		StatusCode: 201,
		Body:       `{"id":"inv_01","data":{"items":[{"id":7}]},"tags":["a","b"],"a":{"b c":1},"price":14.5}`,
		Headers:    []domain.KeyValue{{Key: "Content-Type", Value: "application/json; charset=utf-8"}},
		Timing:     domain.TimingWaterfall{TotalMs: 120},
		SizeBytes:  96,
	}

	out := NewGojaRunner().RunTestScript(context.Background(), `
	  Tapa.test("status equals 201", () => {
	    Tapa.expect(Tapa.response.status).toBe(201);
	  });
	  Tapa.test("header contains", () => {
	    Tapa.expect(Tapa.response.headers["content-type"]).toContain("json");
	  });
	  Tapa.test("deep field exists", () => {
	    Tapa.expect(Tapa.response.json()?.data?.items?.[0]?.id).toBeDefined();
	  });
	  Tapa.test("missing field does not throw", () => {
	    Tapa.expect(Tapa.response.json()?.nope?.deeper?.[3]).toBeUndefined();
	  });
	  Tapa.test("quoted key", () => {
	    Tapa.expect(Tapa.response.json()?.a?.["b c"]).toBe(1);
	  });
	  Tapa.test("matches pattern", () => {
	    Tapa.expect(Tapa.response.json()?.id).toMatch(new RegExp("^inv_"));
	  });
	  Tapa.test("array type", () => {
	    Tapa.expect(Array.isArray(Tapa.response.json()?.tags)).toBe(true);
	  });
	  Tapa.test("type of", () => {
	    Tapa.expect(Tapa.response.json()?.price).toBeTypeOf("number");
	  });
	  Tapa.test("length and one of", () => {
	    Tapa.expect(Tapa.response.json()?.tags).toHaveLength(2);
	    Tapa.expect(Tapa.response.status).toBeOneOf([200, 201]);
	  });
	  Tapa.test("time and size", () => {
	    Tapa.expect(Tapa.response.time).toBeLessThan(500);
	    Tapa.expect(Tapa.response.size).toBeGreaterThanOrEqual(1);
	  });
	  Tapa.test("schema", () => {
	    Tapa.expect(Tapa.response.json()).toMatchSchema({"type":"object","required":["id"]});
	  });
	  Tapa.test("array deep equal", () => {
	    Tapa.expect(Tapa.response.json()?.tags).toEqual(["a","b"]);
	  });
	`, res, nil)

	require.Empty(t, out.ScriptError)
	require.Len(t, out.Assertions, 12)

	for _, a := range out.Assertions {
		assert.True(t, a.Passed, "%s: %s", a.Name, a.Error)
	}
}

func TestExpectEngine_NullableSchemasAndStrictToMatch(t *testing.T) {
	out := runTest(t, `
	  Tapa.test('nullable null is valid', () => { Tapa.expect(null).toMatchSchema({ type: 'string', nullable: true }); });
	  Tapa.test('nullable still checks other values', () => { Tapa.expect(5).toMatchSchema({ type: 'string', nullable: true }); });
	  Tapa.test('without nullable null is rejected', () => { Tapa.expect(null).toMatchSchema({ type: 'string' }); });
	  Tapa.test('type list with null', () => { Tapa.expect(null).toMatchSchema({ type: ['string', 'null'] }); });
	  Tapa.test('toMatch(null)', () => { Tapa.expect('abc').toMatch(null); });
	  Tapa.test('toMatch({})', () => { Tapa.expect('undefined').toMatch({}); });
	  Tapa.test('toMatch(RegExp) ignores g and y', () => { Tapa.expect('abc').toMatch(/B/gi); });
	`, `{}`)

	require.Len(t, out.Assertions, 7)

	passed := make([]bool, 7)
	for i, a := range out.Assertions {
		passed[i] = a.Passed
	}

	assert.Equal(t, []bool{true, false, false, true, false, false, true}, passed)
	assert.Contains(t, out.Assertions[4].Error, "expects a string or a RegExp")
	assert.Contains(t, out.Assertions[5].Error, "expects a string or a RegExp")
}
