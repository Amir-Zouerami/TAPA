package openapi_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/openapi"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// parseTestdata reads a document that Schematica made from a TAPA archive (see testdata) the way
// TAPA does when it pulls a project, so what goes out of TAPA and back in is held to what it was.
func parseTestdata(t *testing.T, name string) (domain.Collection, []domain.Request, *domain.Environment) {
	t.Helper()

	raw, err := os.ReadFile("testdata/" + name)
	require.NoError(t, err)

	col, _, reqs, env, err := openapi.ParseSpec(raw, "Schematica")
	require.NoError(t, err)

	return col, reqs, env
}

func byName(t *testing.T, reqs []domain.Request, name string) domain.Request {
	t.Helper()

	for _, r := range reqs {
		if r.Name == name {
			return r
		}
	}

	require.FailNow(t, "no request named "+name)

	return domain.Request{}
}

func values(rows []domain.KeyValue) map[string]string {
	out := map[string]string{}

	for _, r := range rows {
		if r.Enabled {
			out[r.Key] = r.Value
		}
	}

	return out
}

func TestRoundTrip_FormBodiesKeepTheirFields(t *testing.T) {
	_, reqs, _ := parseTestdata(t, "schematica-import-of-tapa-archive.json")

	login := byName(t, reqs, "Log in")
	assert.Equal(t, domain.BodyURLEncoded, login.BodyFormat)
	require.Len(t, login.FormData, 2)
	assert.Equal(t, "user", login.FormData[0].Key)
	assert.Equal(t, "me", login.FormData[0].Value)
	assert.Equal(t, "text", login.FormData[0].FieldType)
	assert.True(t, login.FormData[0].Enabled)

	upload := byName(t, reqs, "Upload photo")
	assert.Equal(t, domain.BodyFormData, upload.BodyFormat)
	require.Len(t, upload.FormData, 2)
	assert.Equal(t, "caption", upload.FormData[0].Key)
	assert.Equal(t, "hi", upload.FormData[0].Value)
	assert.Equal(t, "photo", upload.FormData[1].Key)
	assert.Equal(t, "file", upload.FormData[1].FieldType)
	assert.Equal(t, "image/png", upload.FormData[1].ContentType)
}

func TestRoundTrip_ParametersKeepTheirExamples(t *testing.T) {
	_, reqs, _ := parseTestdata(t, "schematica-import-of-tapa-archive.json")

	list := byName(t, reqs, "List pets")
	assert.Equal(t, map[string]string{"limit": "10", "status": "available"}, values(list.QueryParams))
	assert.Equal(t, "abc", values(list.Headers)["X-Trace"])

	get := byName(t, reqs, "Get a pet")
	assert.Equal(t, map[string]string{"petId": "42"}, values(get.PathParams))

	// A value TAPA withheld on export stays withheld: the header is there but off.
	var secret domain.KeyValue
	for _, h := range get.Headers {
		if h.Key == "X-Secret" {
			secret = h
		}
	}

	assert.Equal(t, "X-Secret", secret.Key)
	assert.False(t, secret.Enabled)
	assert.Empty(t, secret.Value)
}

func TestRoundTrip_DescriptionsSurvive(t *testing.T) {
	col, reqs, _ := parseTestdata(t, "schematica-import-of-tapa-archive.json")

	assert.Equal(t, "Everything the shop sells.", col.Description)

	list := byName(t, reqs, "List pets")
	assert.Equal(t, "Every pet that is **available** or sold.", list.Description)

	for _, q := range list.QueryParams {
		if q.Key == "status" {
			assert.Equal(t, "Filter by status", q.Description)
		}
	}
}

func TestParseSpec_CookieParametersBecomeCookies(t *testing.T) {
	spec := `
openapi: "3.1.0"
info: {title: Cookies, version: "1"}
paths:
  /me:
    get:
      summary: Me
      parameters:
        - {name: session, in: cookie, example: abc, schema: {type: string}}
      responses: {"200": {description: ok}}
`
	_, _, reqs, _, err := openapi.ParseSpec([]byte(spec), "cookies")
	require.NoError(t, err)
	require.Len(t, reqs, 1)
	assert.Equal(t, map[string]string{"session": "abc"}, values(reqs[0].Cookies))
}

func TestRoundTrip_JSONBodyAuthAndServers(t *testing.T) {
	col, reqs, env := parseTestdata(t, "schematica-import-of-tapa-archive.json")

	add := byName(t, reqs, "Add a pet")
	assert.Equal(t, domain.BodyJSON, add.BodyFormat)
	assert.JSONEq(t, `{"name":"Rex","tags":["good"]}`, add.Body)
	assert.Equal(t, domain.AuthBearer, add.Auth.Type)

	assert.Equal(t, "Pet Shop", col.Name)
	require.NotNil(t, env)
	assert.Equal(t, "https://api.petshop.example/v2", values(env.Variables)["baseUrl"])
}

func TestRoundTrip_RealExportKeepsOneValuePerQueryParameter(t *testing.T) {
	_, reqs, _ := parseTestdata(t, "schematica-import-of-real-tapa-export.json")

	get := byName(t, reqs, "Get order")
	assert.Equal(t, []string{"items"}, queryValues(get.QueryParams, "expand"))
	assert.Equal(t, map[string]string{"id": "7"}, values(get.PathParams))
}

func queryValues(rows []domain.KeyValue, key string) []string {
	var out []string

	for _, r := range rows {
		if r.Key == key && r.Enabled {
			out = append(out, r.Value)
		}
	}

	return out
}

func TestParseSpec_BodyKindsOtherDocumentsUse(t *testing.T) {
	spec := `
openapi: "3.1.0"
info: {title: Kinds, version: "1"}
paths:
  /vendor:
    post:
      summary: Vendor JSON
      requestBody:
        content:
          application/vnd.api+json:
            example: {data: {id: "1"}}
      responses: {"200": {description: ok}}
  /xml:
    post:
      summary: XML
      requestBody:
        content:
          application/xml:
            example: "<a>1</a>"
      responses: {"200": {description: ok}}
  /text:
    post:
      summary: Text
      requestBody:
        content:
          text/plain:
            example: hello
      responses: {"200": {description: ok}}
  /params:
    get:
      summary: Params
      parameters:
        - {name: page, in: query, schema: {type: integer, default: 1}}
        - {name: kind, in: query, schema: {type: string, enum: [a, b]}}
        - {name: ids, in: query, example: [1, 2]}
        - {name: required, in: query, required: true, schema: {type: string}}
      responses: {"200": {description: ok}}
  /form:
    post:
      summary: Form
      requestBody:
        content:
          application/x-www-form-urlencoded:
            schema:
              type: object
              properties:
                name: {type: string, example: Rex}
                tags: {type: array, items: {type: string}}
            example: {tags: [a, b]}
      responses: {"200": {description: ok}}
`
	_, _, reqs, _, err := openapi.ParseSpec([]byte(spec), "kinds")
	require.NoError(t, err)

	vendor := byName(t, reqs, "Vendor JSON")
	assert.Equal(t, domain.BodyJSON, vendor.BodyFormat)
	assert.JSONEq(t, `{"data":{"id":"1"}}`, vendor.Body)
	assert.Equal(t, "application/vnd.api+json", values(vendor.Headers)["Content-Type"])

	xml := byName(t, reqs, "XML")
	assert.Equal(t, domain.BodyXML, xml.BodyFormat)
	assert.Equal(t, "<a>1</a>", xml.Body)

	text := byName(t, reqs, "Text")
	assert.Equal(t, domain.BodyRaw, text.BodyFormat)
	assert.Equal(t, "hello", text.Body)

	params := byName(t, reqs, "Params")
	byKey := map[string]domain.KeyValue{}

	for _, p := range params.QueryParams {
		byKey[p.Key] = p
	}

	// A default or an allowed value fills the field but does not switch it on; an example does.
	assert.Equal(t, domain.KeyValue{Key: "page", Value: "1"}, strip(byKey["page"]))
	assert.Equal(t, domain.KeyValue{Key: "kind", Value: "a"}, strip(byKey["kind"]))
	assert.Equal(t, []string{"1", "2"}, queryValues(params.QueryParams, "ids"))
	assert.True(t, byKey["required"].Enabled)

	form := byName(t, reqs, "Form")
	require.Len(t, form.FormData, 3)
	assert.Equal(t, "name", form.FormData[0].Key)
	assert.Equal(t, "Rex", form.FormData[0].Value)
	assert.Equal(t, []string{"tags", "tags"}, []string{form.FormData[1].Key, form.FormData[2].Key})
	assert.Equal(t, []string{"a", "b"}, []string{form.FormData[1].Value, form.FormData[2].Value})
}

// strip keeps only what a test compares: the key, the value, and whether the row is on.
func strip(kv domain.KeyValue) domain.KeyValue {
	return domain.KeyValue{Key: kv.Key, Value: kv.Value, Enabled: kv.Enabled}
}

func TestExport_FormFieldsKeepTheirValuesAndSkipDisabledOnes(t *testing.T) {
	col := domain.Collection{ID: "c1", Name: "Forms"}
	req := domain.Request{
		ID: "r1", CollectionID: "c1", Name: "Upload", Method: domain.MethodPOST, URL: "{{baseUrl}}/photos",
		BodyFormat: domain.BodyFormData,
		FormData: []domain.MultipartField{
			{Key: "caption", Value: "hi", FieldType: "text", Enabled: true},
			{Key: "photo", FieldType: "file", ContentType: "image/png", Enabled: true},
			{Key: "skip", Value: "x", FieldType: "text", Enabled: false},
		},
	}

	js, err := openapi.ExportCollectionOpenAPI31(col, []domain.Request{req})
	require.NoError(t, err)

	_, _, back, _, err := openapi.ParseSpec([]byte(js), "forms")
	require.NoError(t, err)
	require.Len(t, back, 1)

	assert.Equal(t, domain.BodyFormData, back[0].BodyFormat)
	require.Len(t, back[0].FormData, 2)
	assert.Equal(t, "caption", back[0].FormData[0].Key)
	assert.Equal(t, "hi", back[0].FormData[0].Value)
	assert.Equal(t, "file", back[0].FormData[1].FieldType)
	assert.Equal(t, "image/png", back[0].FormData[1].ContentType)
}

func TestRoundTrip_QueryRequestsComeBackAsQuery(t *testing.T) {
	// Schematica writes OpenAPI 3.2 when a TAPA archive has a QUERY request.
	_, reqs, _ := parseTestdata(t, "schematica-import-of-tapa-archive.json")

	search := byName(t, reqs, "Search with QUERY")
	assert.Equal(t, domain.MethodQUERY, search.Method)
	assert.Equal(t, "{{baseUrl}}/search", search.URL)
}
