package scripting

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// runPre runs a pre-request script and returns the resulting request.
func runPre(t *testing.T, script string, req domain.Request) (domain.Request, map[string]string, error) {
	t.Helper()

	res, err := NewGojaRunner().RunPreRequestScript(context.Background(), script, req, map[string]string{"secret": "s3cret"})

	return res.Request, res.EnvUpdates, err
}

// runTest runs a test script against a JSON response and returns its output.
func runTest(t *testing.T, script, body string) domain.ScriptOutput {
	t.Helper()

	res := domain.ExecutionResult{StatusCode: 200, Body: body}

	return NewGojaRunner().RunTestScript(context.Background(), script, res, map[string]string{})
}

func TestCryptoAPI_KnownVectors(t *testing.T) {
	script := `
	  var c = Tapa.crypto;
	  Tapa.env.set('md5', c.md5('abc'));
	  Tapa.env.set('sha1', c.sha1('abc'));
	  Tapa.env.set('sha256', c.sha256('abc'));
	  Tapa.env.set('sha256b64', c.sha256('abc', 'base64'));
	  Tapa.env.set('hmac', c.hmac('sha256', 'Jefe', 'what do ya want for nothing?'));
	  Tapa.env.set('dyn', c.hash('SHA-256', 'abc'));
	`
	_, env, err := runPre(t, script, domain.Request{})
	require.NoError(t, err)

	assert.Equal(t, "900150983cd24fb0d6963f7d28e17f72", env["md5"])
	assert.Equal(t, "a9993e364706816aba3e25717850c26c9cd0d89d", env["sha1"])
	assert.Equal(t, "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad", env["sha256"])
	assert.Equal(t, "ungWv48Bz+pBQUDeXa4iI7ADYaOWF3qctBD/YfIAFa0=", env["sha256b64"])
	// RFC 4231 test case 2.
	assert.Equal(t, "5bdcc146bf60754e6a042426089575c75a003f089d2739839dec58b964ec3843", env["hmac"])
	assert.Equal(t, env["sha256"], env["dyn"])
}

func TestCryptoAPI_RandomAndUUIDAndLimits(t *testing.T) {
	_, env, err := runPre(t, `
	  Tapa.env.set('rb', Tapa.crypto.randomBytes(16));
	  Tapa.env.set('id', Tapa.crypto.uuid());
	  var n = Tapa.crypto.randomInt(5, 10); if (n < 5 || n >= 10) throw new Error('range');
	`, domain.Request{})
	require.NoError(t, err)
	assert.Len(t, env["rb"], 32)
	assert.Len(t, env["id"], 36)

	for _, bad := range []string{
		`Tapa.crypto.randomBytes(0)`, `Tapa.crypto.randomBytes(100000)`, `Tapa.crypto.sha256()`,
		`Tapa.crypto.hmac('sha999','k','d')`, `Tapa.crypto.sha256('x','rot13')`, `Tapa.crypto.randomInt(5,5)`,
	} {
		_, _, err := runPre(t, bad, domain.Request{})
		assert.Error(t, err, bad)
	}
}

func TestJWT_SignVerifyDecodeAndTamper(t *testing.T) {
	_, env, err := runPre(t, `
	  var token = Tapa.crypto.jwt.sign({sub: 'u1', role: 'admin'}, 'k3y', {expiresInSec: 60, issuedAt: true});
	  Tapa.env.set('token', token);
	  Tapa.env.set('ok', String(Tapa.crypto.jwt.verify(token, 'k3y')));
	  Tapa.env.set('wrongKey', String(Tapa.crypto.jwt.verify(token, 'nope')));
	  var parts = token.split('.');
	  var forged = parts[0] + '.' + Tapa.encoding.base64UrlEncode(JSON.stringify({sub: 'u1', role: 'root'})) + '.' + parts[2];
	  Tapa.env.set('forged', String(Tapa.crypto.jwt.verify(forged, 'k3y')));
	  var d = Tapa.crypto.jwt.decode(token);
	  Tapa.env.set('alg', d.header.alg); Tapa.env.set('sub', d.payload.sub); Tapa.env.set('hasExp', String(typeof d.payload.exp === 'number'));
	  var expired = Tapa.crypto.jwt.sign({sub: 'x', exp: 1}, 'k3y');
	  Tapa.env.set('expired', String(Tapa.crypto.jwt.verify(expired, 'k3y')));
	  Tapa.env.set('none', String(Tapa.crypto.jwt.verify('eyJhbGciOiJub25lIn0.e30.', 'k3y')));
	`, domain.Request{})
	require.NoError(t, err)

	assert.Equal(t, "true", env["ok"])
	assert.Equal(t, "false", env["wrongKey"])
	assert.Equal(t, "false", env["forged"], "a modified payload must not verify")
	assert.Equal(t, "HS256", env["alg"])
	assert.Equal(t, "u1", env["sub"])
	assert.Equal(t, "true", env["hasExp"])
	assert.Equal(t, "false", env["expired"])
	assert.Equal(t, "false", env["none"], "alg=none tokens are never accepted")

	_, _, err = runPre(t, `Tapa.crypto.jwt.sign({}, 'k', {alg: 'RS256'})`, domain.Request{})
	assert.Error(t, err)
}

func TestEncodingAPI(t *testing.T) {
	_, env, err := runPre(t, `
	  var e = Tapa.encoding;
	  Tapa.env.set('b64', e.base64Encode('héllo?>'));
	  Tapa.env.set('b64back', e.base64Decode(e.base64Encode('héllo?>')));
	  Tapa.env.set('b64url', e.base64UrlEncode('??>>'));
	  Tapa.env.set('hex', e.hexEncode('hi'));
	  Tapa.env.set('hexback', e.hexDecode('6869'));
	  Tapa.env.set('url', e.urlEncode('a b&c=d'));
	  Tapa.env.set('btoa', btoa('abc')); Tapa.env.set('atob', atob('YWJj'));
	  Tapa.env.set('nopad', e.base64Decode('YWJj'.slice(0, 3)));
	`, domain.Request{})
	require.NoError(t, err)

	assert.Equal(t, "aMOpbGxvPz4=", env["b64"])
	assert.Equal(t, "héllo?>", env["b64back"])
	assert.Equal(t, "Pz8-Pg", env["b64url"])
	assert.Equal(t, "6869", env["hex"])
	assert.Equal(t, "hi", env["hexback"])
	assert.Equal(t, "a+b%26c%3Dd", env["url"])
	assert.Equal(t, "YWJj", env["btoa"])
	assert.Equal(t, "abc", env["atob"])

	_, _, err = runPre(t, `Tapa.encoding.base64Decode('/w==')`, domain.Request{})
	assert.ErrorContains(t, err, "valid UTF-8")
}

func TestRequestAPI_ScriptCanSignTheOutgoingRequest(t *testing.T) {
	req := domain.Request{
		Method: domain.MethodPOST, URL: "https://api.test/orders", BodyFormat: domain.BodyJSON, Body: `{"id":1}`,
		Headers:     []domain.KeyValue{{ID: "h1", Key: "X-Old", Value: "1", Enabled: true}, {ID: "h2", Key: "Accept", Value: "x", Enabled: true}},
		QueryParams: []domain.KeyValue{{ID: "q1", Key: "page", Value: "1", Enabled: true}},
	}

	out, _, err := runPre(t, `
	  var ts = '1700000000';
	  var sig = Tapa.crypto.hmac('sha256', Tapa.env.get('secret'), ts + '.' + Tapa.request.body);
	  Tapa.request.setHeader('X-Timestamp', ts);
	  Tapa.request.setHeader('X-Signature', sig);
	  Tapa.request.setHeader('accept', 'application/json');
	  Tapa.request.removeHeader('x-old');
	  Tapa.request.setQueryParam('sig', sig.slice(0, 8));
	  Tapa.request.removeQueryParam('page');
	  Tapa.request.setMethod('put');
	  Tapa.request.setUrl('https://api.test/v2/orders');
	  Tapa.request.setBody('{"id":2}');
	  Tapa.env.set('seen', Tapa.request.getHeader('X-Signature') + '|' + Tapa.request.headers['x-timestamp']);
	`, req)
	require.NoError(t, err)

	headers := map[string]string{}
	for _, h := range out.Headers {
		headers[h.Key] = h.Value
	}

	assert.Len(t, headers["X-Signature"], 64)
	assert.Equal(t, "1700000000", headers["X-Timestamp"])
	assert.Equal(t, "application/json", headers["accept"], "setHeader replaces a header regardless of case")
	assert.NotContains(t, headers, "X-Old")
	assert.NotContains(t, headers, "Accept")

	assert.Equal(t, domain.HTTPMethod("PUT"), out.Method)
	assert.Equal(t, "https://api.test/v2/orders", out.URL)
	assert.Equal(t, `{"id":2}`, out.Body)
	assert.Equal(t, domain.BodyJSON, out.BodyFormat, "a JSON body stays JSON")
	require.Len(t, out.QueryParams, 1)
	assert.Equal(t, "sig", out.QueryParams[0].Key)

	assert.Equal(t, "{\"id\":1}", req.Body, "the caller's request is never mutated in place")
	assert.Len(t, req.Headers, 2)
}

func TestRequestAPI_RejectsInjectionAndRollsBackOnFailure(t *testing.T) {
	req := domain.Request{Method: domain.MethodGET, URL: "https://x.test", Headers: []domain.KeyValue{{Key: "A", Value: "1", Enabled: true}}}

	for _, bad := range []string{
		`Tapa.request.setHeader('X-Evil', 'a\r\nInjected: yes')`,
		`Tapa.request.setHeader('Bad Name', 'v')`,
		`Tapa.request.setHeader('', 'v')`,
		`Tapa.request.setMethod('GE T')`,
		`Tapa.request.setUrl('   ')`,
	} {
		_, _, err := runPre(t, bad, req)
		assert.Error(t, err, bad)
	}

	out, env, err := runPre(t, `Tapa.request.setHeader('B', '2'); Tapa.env.set('half', 'done'); throw new Error('boom');`, req)
	require.Error(t, err)
	assert.Len(t, out.Headers, 1, "a failing script must not half-apply its edits")
	assert.Equal(t, "done", env["half"], "variables set before the failure are still reported, as before")
}

func TestExpect_MatchersAndNot(t *testing.T) {
	body := `{"user":{"name":"Ada","tags":["a","b"],"age":36},"items":[{"id":1},{"id":2}],"ok":true,"none":null}`

	out := runTest(t, `
	  var r = Tapa.response.json();
	  Tapa.test('basic', function () {
	    Tapa.expect(r.user.name).toBe('Ada');
	    Tapa.expect(r.user.name).not.toBe('Bob');
	    Tapa.expect(r.user.tags).toContain('a');
	    Tapa.expect(r.user.tags).not.toContain('z');
	    Tapa.expect(r.items).toHaveLength(2);
	    Tapa.expect(r.ok).toBeTruthy(); Tapa.expect(r.none).toBeNull(); Tapa.expect(r.missing).toBeUndefined();
	    Tapa.expect(r.user.age).toBeGreaterThanOrEqual(36); Tapa.expect(r.user.age).toBeLessThan(40);
	    Tapa.expect(0.1 + 0.2).toBeCloseTo(0.3);
	    Tapa.expect('Ada').toMatch(/^a/i); Tapa.expect('Ada').toMatch('d');
	    Tapa.expect('Ada').not.toMatch(/^b/);
	    Tapa.expect(r).toHaveProperty('user.tags[1]', 'b');
	    Tapa.expect(r).toHaveProperty('items[0].id');
	    Tapa.expect(r).not.toHaveProperty('user.email');
	    Tapa.expect(200).toBeOneOf([200, 201]);
	    Tapa.expect({a: [1, 2]}).toEqual({a: [1, 2]});
	  });
	  Tapa.test('failure message names both sides', function () { Tapa.expect(r.user.name).toBe('Bob'); });
	  Tapa.test('not failure', function () { Tapa.expect(r.user.name).not.toBe('Ada'); });
	`, body)

	require.Len(t, out.Assertions, 3, out.ScriptError)
	assert.True(t, out.Assertions[0].Passed, out.Assertions[0].Error)
	assert.False(t, out.Assertions[1].Passed)
	assert.Contains(t, out.Assertions[1].Error, `expected 'Ada' to be 'Bob'`)
	assert.False(t, out.Assertions[2].Passed)
	assert.Contains(t, out.Assertions[2].Error, `expected 'Ada' not to be 'Ada'`)
}

func TestExpect_JSONSchema(t *testing.T) {
	body := `{"id":7,"name":"Ada","email":"ada@example.com","roles":["admin"],"extra":1}`
	schema := `{"type":"object","required":["id","name","email"],"properties":{
	  "id":{"type":"integer","minimum":1},"name":{"type":"string","minLength":2},
	  "email":{"type":"string","pattern":"^[^@]+@[^@]+$"},"roles":{"type":"array","items":{"enum":["admin","user"]},"minItems":1}},
	  "additionalProperties":false}`

	out := runTest(t, `
	  var r = Tapa.response.json();
	  Tapa.test('rejects the unexpected property', function () { Tapa.expect(r).toMatchSchema(`+schema+`); });
	  Tapa.test('passes once it is allowed', function () {
	    var s = `+schema+`; s.additionalProperties = true; Tapa.expect(r).toMatchSchema(s);
	  });
	  Tapa.test('type error is reported with a path', function () {
	    Tapa.expect({id: 'x', name: 'A', email: 'nope', roles: []}).toMatchSchema(`+schema+`);
	  });
	  Tapa.test('not.toMatchSchema', function () { Tapa.expect({id: 'x'}).not.toMatchSchema({type: 'object', required: ['id'], properties: {id: {type: 'integer'}}}); });
	`, body)

	require.Len(t, out.Assertions, 4, out.ScriptError)
	assert.False(t, out.Assertions[0].Passed)
	assert.Contains(t, out.Assertions[0].Error, `unexpected property "extra"`)
	assert.True(t, out.Assertions[1].Passed, out.Assertions[1].Error)
	assert.False(t, out.Assertions[2].Passed)
	assert.Contains(t, out.Assertions[2].Error, "$.id: expected type integer")
	assert.Contains(t, out.Assertions[2].Error, "$.email")
	assert.Contains(t, out.Assertions[2].Error, "fewer than 1 items")
	assert.True(t, out.Assertions[3].Passed, out.Assertions[3].Error)
}

func TestExpect_RegexIsLinearTimeSoHostilePatternsCannotHang(t *testing.T) {
	out := runTest(t, `Tapa.test('redos', function () { Tapa.expect('aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa!').toMatch(/^(a+)+$/); });`, `{}`)

	require.Len(t, out.Assertions, 1, out.ScriptError)
	assert.False(t, out.Assertions[0].Passed, "the pattern does not match, and it returns instantly")
}

func TestFakerAPI_InScripts(t *testing.T) {
	_, env, err := runPre(t, `
	  Tapa.env.set('name', Tapa.faker.person.fullName());
	  Tapa.env.set('fa', Tapa.faker.fa.person.firstName());
	  Tapa.env.set('nid', Tapa.faker.iran.nationalId());
	  Tapa.env.set('isDate', String(Tapa.faker.date.past() instanceof Date));
	  Tapa.env.set('num', String(Tapa.faker.number.int({ min: 5, max: 5 })));
	`, domain.Request{})
	require.NoError(t, err)

	assert.NotEmpty(t, env["name"])
	assert.Regexp(t, `[\x{0600}-\x{06FF}]`, env["fa"])
	assert.Regexp(t, `^\d{10}$`, env["nid"])
	assert.Equal(t, "true", env["isDate"])
	assert.Equal(t, "5", env["num"])
}

func TestFakerAPI_SeedGivesRepeatableData(t *testing.T) {
	_, env, err := runPre(t, `
	  Tapa.faker.seed(99);
	  var a = [Tapa.faker.person.fullName(), Tapa.faker.internet.email()].join('|');
	  Tapa.faker.seed(99);
	  var b = [Tapa.faker.person.fullName(), Tapa.faker.internet.email()].join('|');
	  Tapa.env.set('same', String(a === b));
	`, domain.Request{})
	require.NoError(t, err)
	assert.Equal(t, "true", env["same"])
}

func TestFakerAPI_BadCallsAreCatchable(t *testing.T) {
	_, env, err := runPre(t, `
	  try { Tapa.faker.string.alpha(1000000000); Tapa.env.set('big', 'allowed'); }
	  catch (e) { Tapa.env.set('big', 'blocked'); }
	  try { Tapa.faker.helpers.arrayElement(function () {}); Tapa.env.set('fn', 'allowed'); }
	  catch (e) { Tapa.env.set('fn', 'blocked'); }
	`, domain.Request{})
	require.NoError(t, err)
	assert.Equal(t, "blocked", env["big"])
	assert.Equal(t, "blocked", env["fn"])
}

func TestFakerAPI_SeedDoesNotLeakIntoLaterScripts(t *testing.T) {
	later := func() string {
		_, env, err := runPre(t, `Tapa.env.set('id', Tapa.faker.string.uuid());`, domain.Request{})
		require.NoError(t, err)

		return env["id"]
	}
	seeded := func() {
		_, _, err := runPre(t, `Tapa.faker.seed(7); Tapa.faker.string.uuid();`, domain.Request{})
		require.NoError(t, err)
	}

	seeded()
	first := later()
	seeded()
	second := later()
	assert.NotEqual(t, first, second, "a script's seed must not make later scripts repeat values")
}

func TestTapaVariablesLogAndResponseText(t *testing.T) {
	_, env, err := runPre(t, `
	  Tapa.variables.set('a', '1');
	  Tapa.env.set('b', Tapa.variables.get('a') + '2');
	  Tapa.log('hello', { id: 7 }, [1, 2]);
	`, domain.Request{})
	require.NoError(t, err)
	assert.Equal(t, "1", env["a"])
	assert.Equal(t, "12", env["b"])

	res := domain.ExecutionResult{StatusCode: 200, Body: `{"x":1}`}
	out := NewGojaRunner().RunTestScript(context.Background(), `
	  Tapa.log('text:', Tapa.response.text(), { k: [1, 2] });
	  Tapa.test('same as body', () => { Tapa.expect(Tapa.response.text()).toBe(Tapa.response.body); });
	`, res, map[string]string{})
	require.Empty(t, out.ScriptError)
	assert.Equal(t, []string{`text: {"x":1} {"k":[1,2]}`}, out.ConsoleLogs)
	require.Len(t, out.Assertions, 1)
	assert.True(t, out.Assertions[0].Passed, out.Assertions[0].Error)
}

func TestFakerAPI_RangesAndNullOptions(t *testing.T) {
	_, env, err := runPre(t, `
	  var n = Tapa.faker.number.int({ min: 100000, max: 999999 });
	  Tapa.env.set('inRange', String(n >= 100000 && n <= 999999));
	  Tapa.env.set('mobile', Tapa.faker.iran.mobile(null));
	  Tapa.env.set('landline', Tapa.faker.iran.landline(undefined));
	`, domain.Request{})
	require.NoError(t, err)
	assert.Equal(t, "true", env["inRange"])
	assert.Regexp(t, `^09\d{9}$`, env["mobile"])
	assert.Regexp(t, `^0\d{10}$`, env["landline"])
}
