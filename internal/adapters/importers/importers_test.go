package importers_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/importers"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

func TestParseCURL_And_DotEnv(t *testing.T) {
	req, err := importers.ParseCURL(`curl -X POST https://api.example.com/v1/login -H "Content-Type: application/json" -d '{"user":"amir"}'`)
	require.NoError(t, err)
	assert.Equal(t, domain.MethodPOST, req.Method)
	assert.Equal(t, "https://api.example.com/v1/login", req.URL)
	assert.Equal(t, domain.BodyJSON, req.BodyFormat)
	require.Len(t, req.Headers, 1)
	assert.Equal(t, "Content-Type", req.Headers[0].Key)

	vars := importers.ParseDotEnv("API_URL=https://local.test\nAPI_SECRET_KEY=supersecret\n")
	require.Len(t, vars, 2)
	assert.False(t, vars[0].IsSecret)
	assert.True(t, vars[1].IsSecret)

	redacted := importers.ParseDotEnv("KEEP=ok\nSKIP1=" + domain.RedactedPlaceholder + "\nSKIP2=" + domain.KeychainPlaceholder + "\n")
	require.Len(t, redacted, 1)
	assert.Equal(t, "KEEP", redacted[0].Key)
}

func TestParseBruno_HAR_Insomnia_And_Archive(t *testing.T) {
	bru := "meta {\n  name: Create User\n}\npost {\n  url: https://api.test/users\n}\nheaders {\n  X-Test: yes\n}\nbody:json {\n  {\"name\":\"Amir\"}\n}\n"
	bReq, err := importers.ParseBruno(bru, "create.bru")
	require.NoError(t, err)
	assert.Equal(t, domain.MethodPOST, bReq.Method)
	assert.Equal(t, "Create User", bReq.Name)
	assert.Equal(t, domain.BodyJSON, bReq.BodyFormat)

	har := `{"log":{"entries":[{"request":{"method":"GET","url":"https://api.test/ping","headers":[{"name":"Accept","value":"application/json"}]}}]}}`
	hCol, hReqs, err := importers.ParseHAR([]byte(har))
	require.NoError(t, err)
	assert.NotEmpty(t, hCol.ID)
	require.Len(t, hReqs, 1)
	assert.Equal(t, "https://api.test/ping", hReqs[0].URL)

	arcStr, err := importers.ExportTapaArchive([]domain.Collection{hCol}, nil, hReqs, []domain.Environment{{
		ID:        "env-1",
		Name:      "Prod",
		Variables: []domain.KeyValue{{ID: "1", Key: "SECRET", Value: "raw-secret", IsSecret: true, Enabled: true}},
	}}, nil)
	require.NoError(t, err)
	assert.Contains(t, arcStr, "***REDACTED***")
	assert.NotContains(t, arcStr, "raw-secret")
}

func TestParseCURL_RepeatedDataAndGluedMethod(t *testing.T) {
	req, err := importers.ParseCURL(`curl -XPUT https://api.example.com/x -d a=1 -d b=2 --data-urlencode "c=3"`)
	require.NoError(t, err)
	assert.Equal(t, domain.MethodPUT, req.Method)
	assert.Equal(t, "https://api.example.com/x", req.URL)
	assert.Equal(t, "a=1&b=2&c=3", req.Body)
}

func TestParseDotEnv_ExportPrefix(t *testing.T) {
	vars := importers.ParseDotEnv("export API_TOKEN=abc\nPLAIN=1\n")
	require.Len(t, vars, 2)
	assert.Equal(t, "API_TOKEN", vars[0].Key)
	assert.True(t, vars[0].IsSecret)
}

func TestScrubCollection_RedactsSharedHeaders(t *testing.T) {
	col := redact.ScrubCollection(domain.Collection{
		SharedHeaders: []domain.KeyValue{{Key: "Authorization", Value: "Bearer s3cret", Enabled: true}, {Key: "Accept", Value: "json", Enabled: true}},
	})
	assert.Equal(t, "***REDACTED***", col.SharedHeaders[0].Value)
	assert.Equal(t, "json", col.SharedHeaders[1].Value)
}

func TestParsePostmanV21_AuthAndVariables(t *testing.T) {
	raw := `{"info":{"name":"C"},
	 "auth":{"type":"bearer","bearer":[{"key":"token","value":"abc"}]},
	 "variable":[{"key":"baseUrl","value":"https://x.test"}],
	 "item":[{"name":"r","request":{"method":"GET","url":"{{baseUrl}}/a",
	   "auth":{"type":"basic","basic":[{"key":"username","value":"u"},{"key":"password","value":"p"}]}}},
	  {"name":"r2","request":{"method":"GET","url":"{{baseUrl}}/b"}}]}`
	col, _, reqs, err := importers.ParsePostmanV21([]byte(raw))
	require.NoError(t, err)
	assert.Equal(t, domain.AuthBearer, col.SharedAuth.Type)
	assert.Equal(t, "abc", col.SharedAuth.BearerToken)
	require.Len(t, col.Variables, 1)
	assert.Equal(t, "https://x.test", col.Variables[0].Value)
	assert.Equal(t, domain.AuthBasic, reqs[0].Auth.Type)
	assert.Equal(t, domain.AuthInherit, reqs[1].Auth.Type)
}

func TestParseCURL_BundledFlags(t *testing.T) {
	req, err := importers.ParseCURL(`curl -skX POST https://x.test/a -sS`)
	require.NoError(t, err)
	assert.Equal(t, domain.MethodPOST, req.Method)
	assert.False(t, req.VerifySSL)
	assert.Equal(t, "https://x.test/a", req.URL)

	req, err = importers.ParseCURL(`curl -XDELETE https://x.test/b`)
	require.NoError(t, err)
	assert.Equal(t, domain.MethodDELETE, req.Method)
}

func TestParsePostmanV21_FolderAuth(t *testing.T) {
	raw := `{"info":{"name":"C"},"item":[{"name":"F","auth":{"type":"bearer","bearer":[{"key":"token","value":"t"}]},
	 "item":[{"name":"r","request":{"method":"GET","url":"http://x/a"}}]}]}`
	_, folders, _, err := importers.ParsePostmanV21([]byte(raw))
	require.NoError(t, err)
	require.Len(t, folders, 1)
	assert.Equal(t, "t", folders[0].SharedAuth.BearerToken)
}

func TestParseCURL_BrowserStyleANSIQuotesAndDefaults(t *testing.T) {
	req, err := importers.ParseCURL(`curl 'https://x.test/api' -X POST -H 'Content-Type: application/json' --data-raw $'{"a":"b\nc","q":"it\'s"}' -A 'ua/1' -b 'sid=1'`)
	require.NoError(t, err)
	assert.Equal(t, domain.BodyJSON, req.BodyFormat)
	assert.Equal(t, "{\"a\":\"b\nc\",\"q\":\"it's\"}", req.Body)
	assert.False(t, req.FollowRedirects, "curl does not follow redirects without -L")
	assert.Equal(t, "POST https://x.test/api", req.Name)

	headers := map[string]string{}
	for _, h := range req.Headers {
		headers[h.Key] = h.Value
	}
	assert.Equal(t, "ua/1", headers["User-Agent"])
	assert.Equal(t, "sid=1", headers["Cookie"])
}

func TestParseCURL_FormDefaultContentTypeAndFollow(t *testing.T) {
	req, err := importers.ParseCURL(`curl -L https://x.test/login -d 'user=a&pass=b'`)
	require.NoError(t, err)
	assert.True(t, req.FollowRedirects)
	assert.Equal(t, domain.BodyRaw, req.BodyFormat)
	assert.Equal(t, "POST https://x.test/login", req.Name, "name reflects the final method")

	var contentType string
	for _, h := range req.Headers {
		if h.Key == "Content-Type" {
			contentType = h.Value
		}
	}
	assert.Equal(t, "application/x-www-form-urlencoded", contentType)

	jsonReq, err := importers.ParseCURL(`curl https://x.test/j --json '{"k":1}'`)
	require.NoError(t, err)
	assert.Equal(t, domain.MethodPOST, jsonReq.Method)
	assert.Equal(t, domain.BodyJSON, jsonReq.BodyFormat)
}

func TestParsePostmanV21_SchemaVariantsDoNotFailImport(t *testing.T) {
	raw := `{"info":{"name":"V","description":{"content":"rich","type":"text/markdown"}},
	 "item":[
	  {"name":"shorthand","request":"https://x.test/short"},
	  {"name":"files","request":{"method":"POST","url":{"host":["x","test"],"protocol":"https","path":["up","load"],
	     "query":[{"key":"a","value":"1"},{"key":"off","value":"2","disabled":true}],"variable":[{"key":"id","value":"7"}]},
	   "body":{"mode":"formdata","formdata":[{"key":"f","type":"file","src":["/tmp/a","/tmp/b"]},{"key":"n","value":"v"}]},
	   "auth":{"type":"oauth2","oauth2":[{"key":"accessToken","value":"tok"}]}}},
	  {"name":"bin","request":{"method":"PUT","url":"https://x.test/b","body":{"mode":"file","file":{"src":"/tmp/blob"}}}}]}`
	col, _, reqs, err := importers.ParsePostmanV21([]byte(raw))
	require.NoError(t, err)
	assert.Equal(t, "rich", col.Description)
	require.Len(t, reqs, 3)

	assert.Equal(t, "https://x.test/short", reqs[0].URL)
	assert.Equal(t, domain.MethodGET, reqs[0].Method)

	assert.Equal(t, "https://x.test/up/load", reqs[1].URL)
	require.Len(t, reqs[1].QueryParams, 2)
	assert.False(t, reqs[1].QueryParams[1].Enabled)
	assert.Equal(t, "7", reqs[1].PathParams[0].Value)
	assert.Equal(t, domain.AuthOAuth2, reqs[1].Auth.Type)
	assert.Equal(t, "tok", reqs[1].Auth.OAuth2Token)
	assert.Equal(t, "file", reqs[1].FormData[0].FieldType)

	assert.Equal(t, domain.BodyBinary, reqs[2].BodyFormat)
}

func TestParseInsomniaV4_AuthBodiesEnvironmentAndOrder(t *testing.T) {
	raw := `{"resources":[
	 {"_id":"wrk_1","_type":"workspace","name":"My API","description":"docs"},
	 {"_id":"env_base","_type":"environment","parentId":"wrk_1","data":{"host":"https://x.test","retries":3,"debug":true,"nested":{"a":1}}},
	 {"_id":"req_b","_type":"request","parentId":"wrk_1","name":"Second","method":"POST","url":"{{ host }}/b","metaSortKey":2,
	  "authentication":{"type":"bearer","token":"tok"},
	  "body":{"mimeType":"application/x-www-form-urlencoded","params":[{"name":"a","value":"1"},{"name":"off","value":"2","disabled":true}]}},
	 {"_id":"req_a","_type":"request","parentId":"fld_1","name":"First","method":"POST","url":"{{ host }}/a","metaSortKey":1,
	  "authentication":{"type":"basic","username":"u","password":"p"},
	  "body":{"mimeType":"application/graphql","text":"{\"query\":\"{ me }\",\"variables\":{\"id\":1}}"}},
	 {"_id":"fld_1","_type":"request_group","parentId":"wrk_1","name":"Group","metaSortKey":0}]}`

	col, folders, reqs, err := importers.ParseInsomniaV4([]byte(raw))
	require.NoError(t, err)

	assert.Equal(t, "My API", col.Name)
	vars := map[string]string{}
	for _, v := range col.Variables {
		vars[v.Key] = v.Value
	}
	assert.Equal(t, map[string]string{"host": "https://x.test", "retries": "3", "debug": "true"}, vars)

	require.Len(t, folders, 1)
	require.Len(t, reqs, 2)
	assert.Equal(t, "First", reqs[0].Name, "requests follow Insomnia's sort order")
	assert.Equal(t, folders[0].ID, reqs[0].FolderID)
	assert.Equal(t, domain.AuthBasic, reqs[0].Auth.Type)
	assert.Equal(t, domain.BodyGraphQL, reqs[0].BodyFormat)
	assert.Equal(t, "{ me }", reqs[0].GraphQL.Query)

	assert.Equal(t, domain.AuthBearer, reqs[1].Auth.Type)
	assert.Equal(t, domain.BodyURLEncoded, reqs[1].BodyFormat)
	require.Len(t, reqs[1].FormData, 2)
	assert.False(t, reqs[1].FormData[1].Enabled)
}

func TestTapaArchive_ExamplesAreExportedScrubbed(t *testing.T) {
	arcStr, err := importers.ExportTapaArchive(nil, nil, nil, nil, []domain.RequestExample{{
		ID: "ex-1", RequestID: "r1", Name: "login", StatusCode: 200,
		Headers: []domain.KeyValue{
			{Key: "Set-Cookie", Value: "session=abc123", Enabled: true},
			{Key: "Content-Type", Value: "application/json", Enabled: true},
		},
		Body: `{"user":"ann","access_token":"tok-999"}`,
	}})
	require.NoError(t, err)

	assert.NotContains(t, arcStr, "abc123")
	assert.NotContains(t, arcStr, "tok-999")
	assert.Contains(t, arcStr, "application/json")
	assert.Contains(t, arcStr, `\"user\": \"ann\"`)

	arc, err := importers.ParseTapaArchive([]byte(arcStr))
	require.NoError(t, err)
	require.Len(t, arc.Examples, 1)
	assert.Equal(t, "login", arc.Examples[0].Name)
}

func TestTapaArchive_OlderArchivesWithoutExamplesStillParse(t *testing.T) {
	arc, err := importers.ParseTapaArchive([]byte(`{"version":"1.0","collections":[],"folders":[],"requests":[],"environments":[]}`))
	require.NoError(t, err)
	assert.Empty(t, arc.Examples)
}

func TestExportPostmanV21_KeepsQueryRowsAndPathValues(t *testing.T) {
	col := domain.Collection{ID: "c1", Name: "Shop"}
	req := domain.Request{
		ID: "r1", CollectionID: "c1", Name: "List", Method: domain.MethodGET,
		URL: "{{baseUrl}}/pets/:id?limit=10&status=old",
		QueryParams: []domain.KeyValue{
			{Key: "status", Value: "available", Enabled: true},
			{Key: "draft", Value: "x", Enabled: false},
		},
		PathParams: []domain.KeyValue{{Key: "id", Value: "7", Enabled: true}},
	}

	raw, err := importers.ExportPostmanV21(col, nil, []domain.Request{req})
	require.NoError(t, err)

	// What Postman shows: the text holds what is sent, the disabled row is only in `query`.
	var doc struct {
		Item []struct {
			Request struct {
				URL struct {
					Raw   string `json:"raw"`
					Query []struct {
						Key      string `json:"key"`
						Value    string `json:"value"`
						Disabled bool   `json:"disabled"`
					} `json:"query"`
				} `json:"url"`
			} `json:"request"`
		} `json:"item"`
	}
	require.NoError(t, json.Unmarshal([]byte(raw), &doc))
	require.Len(t, doc.Item, 1)
	assert.Equal(t, "{{baseUrl}}/pets/:id?limit=10&status=available", doc.Item[0].Request.URL.Raw)
	require.Len(t, doc.Item[0].Request.URL.Query, 3)

	// And back into TAPA, nothing was lost or doubled.
	_, _, back, err := importers.ParsePostmanV21([]byte(raw))
	require.NoError(t, err)
	require.Len(t, back, 1)

	rows := map[string]domain.KeyValue{}
	for _, q := range back[0].QueryParams {
		rows[q.Key] = q
	}

	assert.Equal(t, "10", rows["limit"].Value)
	assert.True(t, rows["limit"].Enabled)
	assert.Equal(t, "available", rows["status"].Value)
	assert.True(t, rows["status"].Enabled)
	assert.False(t, rows["draft"].Enabled)
	require.Len(t, back[0].PathParams, 1)
	assert.Equal(t, "7", back[0].PathParams[0].Value)
}
