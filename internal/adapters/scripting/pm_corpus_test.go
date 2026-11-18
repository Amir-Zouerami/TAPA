package scripting_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func pmResponse() domain.ExecutionResult {
	return domain.ExecutionResult{
		StatusCode: 200,
		StatusText: "OK",
		Body:       `{"id":7,"items":[1,2],"token":"abc"}`,
		Timing:     domain.TimingWaterfall{TotalMs: 42},
		Headers:    []domain.KeyValue{{Key: "Content-Type", Value: "application/json"}},
	}
}

// Typical scripts from exported Postman collections must run unchanged.
func TestPMCorpus_CommonTestScriptsPass(t *testing.T) {
	scripts := map[string]string{
		"status":        `pm.test("a", () => { pm.response.to.have.status(200); })`,
		"status text":   `pm.test("a", () => { pm.response.to.have.status("OK"); })`,
		"chai equal":    `pm.test("a", () => { pm.expect(pm.response.code).to.equal(200) })`,
		"chai property": `pm.test("a", () => { pm.expect(pm.response.json()).to.have.property('id') })`,
		"chai array":    `pm.test("a", () => { pm.expect(pm.response.json().items).to.be.an('array').that.is.not.empty })`,
		"response time": `pm.test("a", () => { pm.expect(pm.response.responseTime).to.be.below(500) })`,
		"text include":  `pm.test("a", () => { pm.expect(pm.response.text()).to.include('abc') })`,
		"deep equal":    `pm.test("a", () => { pm.expect(pm.response.json().items).to.eql([1, 2]) })`,
		"be ok":         `pm.test("a", () => { pm.response.to.be.ok })`,
		"be success":    `pm.test("a", () => { pm.response.to.be.success })`,
		"be json":       `pm.test("a", () => { pm.response.to.be.json })`,
		"have header":   `pm.test("a", () => { pm.response.to.have.header('Content-Type') })`,
		"header value":  `pm.test("a", () => { pm.response.to.have.header('content-type', 'application/json') })`,
		"json body":     `pm.test("a", () => { pm.response.to.have.jsonBody('items[1]', 2) })`,
		"headers get":   `pm.test("a", () => { pm.expect(pm.response.headers.get('Content-Type')).to.include('json') })`,
		"unset and has": `pm.environment.set('a', '1'); pm.environment.unset('a'); pm.test("a", () => { pm.expect(pm.environment.has('a')).to.be.false })`,
		"scopes":        `pm.globals.set('g', 1); pm.collectionVariables.set('c', {x: 1}); pm.test("a", () => { pm.expect(pm.variables.get('g')).to.equal('1') })`,
		"replaceIn":     `pm.test("a", () => { pm.expect(pm.variables.replaceIn('x-{{token}}-{{missing}}')).to.equal('x-T-{{missing}}') })`,
		"skip":          `pm.test.skip("later", () => { throw new Error("never runs") })`,
		"legacy":        `postman.setEnvironmentVariable('k', 'v'); tests['code is 200'] = responseCode.code === 200; var j = JSON.parse(responseBody); tests['id'] = j.id === 7;`,
	}

	runner := scripting.NewGojaRunner()
	for name, script := range scripts {
		t.Run(name, func(t *testing.T) {
			out := runner.RunTestScript(context.Background(), script, pmResponse(), map[string]string{"token": "T"})
			assert.Empty(t, out.ScriptError)

			for _, a := range out.Assertions {
				assert.True(t, a.Passed, "%s: %s", a.Name, a.Error)
			}
		})
	}
}

func TestPMCorpus_PreRequestScriptsEditTheRequest(t *testing.T) {
	runner := scripting.NewGojaRunner()
	res, err := runner.RunPreRequestScript(context.Background(), `
		pm.request.headers.add({key: 'X-Trace', value: pm.variables.replaceIn('{{trace}}')});
		pm.request.headers.upsert({key: 'X-Trace', value: 'two'});
		pm.request.url.addQueryParams(['a=1']);
		pm.variables.set('seen', pm.request.url.getHost() + pm.request.url.getPath());
	`, domain.Request{Method: domain.MethodGET, URL: "https://api.test/v1/items"}, map[string]string{"trace": "t-1"})
	require.NoError(t, err)

	assert.Equal(t, "api.test/v1/items", res.EnvUpdates["seen"])
	require.Len(t, res.Request.QueryParams, 1)
	assert.Equal(t, "a", res.Request.QueryParams[0].Key)

	var trace []string
	for _, h := range res.Request.Headers {
		if h.Key == "X-Trace" {
			trace = append(trace, h.Value)
		}
	}

	assert.Equal(t, []string{"two"}, trace)
}

func TestPMCorpus_UnsupportedAPIsFailLoudly(t *testing.T) {
	runner := scripting.NewGojaRunner()

	for script, want := range map[string]string{
		`pm.execution.setNextRequest(null)`: "setNextRequest is not supported",
		`postman.setNextRequest("x")`:       "setNextRequest is not supported",
		`pm.cookies.get("x")`:               "pm.cookies is not supported",
		`require("lodash")`:                 "not available in the TAPA sandbox",
	} {
		out := runner.RunTestScript(context.Background(), script, pmResponse(), nil)
		assert.Contains(t, out.ScriptError, want, script)
	}
}

func TestPMSendRequest_UsesTheAppExecutorAndReturnsPostmanShape(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"method":"` + r.Method + `","auth":"` + r.Header.Get("X-Auth") + `"}`))
	}))
	defer srv.Close()

	runner := scripting.NewGojaRunner().WithExecutor(httpx.NewExecutor())
	out := runner.RunTestScript(context.Background(), `
		pm.sendRequest({url: '`+srv.URL+`', method: 'POST', header: [{key: 'X-Auth', value: 'k1'}], body: {mode: 'raw', raw: '{}'}}, (err, res) => {
			pm.test('callback got the response', () => {
				pm.expect(err).to.equal(null);
				pm.expect(res.code).to.equal(200);
				pm.expect(res.json().method).to.equal('POST');
				pm.expect(res.json().auth).to.equal('k1');
			});
		});
		pm.sendRequest('http://127.0.0.1:1/', (err, res) => {
			pm.test('transport errors reach the callback', () => { pm.expect(err).to.be.an('error'); });
		});
	`, pmResponse(), nil)

	assert.Empty(t, out.ScriptError)
	require.Len(t, out.Assertions, 2)

	for _, a := range out.Assertions {
		assert.True(t, a.Passed, "%s: %s", a.Name, a.Error)
	}
}

func TestPMSendRequest_NeedsAnExecutor(t *testing.T) {
	out := scripting.NewGojaRunner().RunTestScript(context.Background(),
		`pm.sendRequest('http://example.test', (err) => { pm.test('reports', () => { pm.expect(err.message).to.include('not available') }) })`,
		pmResponse(), nil)
	require.Len(t, out.Assertions, 1)
	assert.True(t, out.Assertions[0].Passed, out.Assertions[0].Error)
}
