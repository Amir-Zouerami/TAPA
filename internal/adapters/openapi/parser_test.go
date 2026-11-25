package openapi_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/openapi"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestParseSpec_OpenAPI30(t *testing.T) {
	spec := `
openapi: "3.0.3"
info:
  title: Petstore Sample
  version: "1.0.0"
servers:
  - url: https://pets.example.com/v1
paths:
  /pets/{petId}:
    get:
      summary: Get Pet by ID
      tags: [Pets]
      parameters:
        - name: petId
          in: path
          required: true
          schema:
            type: string
      responses:
        "200":
          description: OK
`
	col, folders, reqs, env, err := openapi.ParseSpec([]byte(spec), "petstore.yaml")
	require.NoError(t, err)
	assert.Equal(t, "Petstore Sample", col.Name)
	require.Len(t, folders, 1)
	assert.Equal(t, "Pets", folders[0].Name)
	require.Len(t, reqs, 1)
	assert.Equal(t, "Get Pet by ID", reqs[0].Name)
	assert.Equal(t, "{{baseUrl}}/pets/{petId}", reqs[0].URL)
	require.NotNil(t, env)
	assert.Equal(t, "https://pets.example.com/v1", env.Variables[0].Value)
}

func TestExportCollectionOpenAPI31_RoundTripsThroughImporter(t *testing.T) {
	col := domain.Collection{ID: "c1", Name: "Pets API", Description: "demo"}
	reqs := []domain.Request{
		{
			ID: "r1", CollectionID: "c1", Name: "Get pet", Method: domain.MethodGET,
			URL:         "https://api.example.com/pets/:petId?verbose=true",
			QueryParams: []domain.KeyValue{{Key: "verbose", Value: "true", Enabled: true}},
			Headers: []domain.KeyValue{
				{Key: "X-Trace", Value: "abc", Enabled: true},
				{Key: "Authorization", Value: "Bearer SECRET", Enabled: true},
			},
			Auth: domain.AuthConfig{Type: domain.AuthBearer, BearerToken: "SECRET"},
		},
		{
			ID: "r2", CollectionID: "c1", Name: "Create pet", Method: domain.MethodPOST,
			URL: "{{baseUrl}}/pets", BodyFormat: domain.BodyJSON, Body: `{"name":"Rex","token":"SECRET2"}`,
			LifecycleStatus: "Deprecated",
		},
		{ID: "other", CollectionID: "zzz", Name: "ignored", Method: domain.MethodGET, URL: "http://x/y"},
	}

	doc, err := openapi.ExportCollectionOpenAPI31(col, reqs)
	require.NoError(t, err)

	assert.NotContains(t, doc, "SECRET", "credentials must never be exported")
	assert.Contains(t, doc, `"/pets/{petId}"`)
	assert.Contains(t, doc, `"bearerAuth"`)
	assert.Contains(t, doc, `"deprecated": true`)
	assert.Contains(t, doc, `"url": "https://api.example.com"`)
	assert.NotContains(t, doc, "ignored")

	// The result must be a spec our own importer accepts, with the path parameter declared.
	_, _, imported, _, err := openapi.ParseSpec([]byte(doc), "export")
	require.NoError(t, err)
	require.Len(t, imported, 2)

	var withPathParam int
	for _, r := range imported {
		if len(r.PathParams) == 1 && r.PathParams[0].Key == "petId" {
			withPathParam++
		}
	}
	assert.Equal(t, 1, withPathParam)

	yml, err := openapi.ExportCollectionOpenAPI31YAML(col, reqs)
	require.NoError(t, err)
	assert.Contains(t, yml, "openapi: 3.1.0")
}

func TestParseSpec_MapsSecuritySchemesToAuth(t *testing.T) {
	spec := `openapi: 3.0.3
info: {title: Sec, version: "1"}
security:
  - bearerAuth: []
paths:
  /a:
    get: {summary: inherits-global, responses: {"200": {description: ok}}}
  /b:
    get: {summary: key-in-query, security: [{keyAuth: []}], responses: {"200": {description: ok}}}
  /c:
    get: {summary: public, security: [], responses: {"200": {description: ok}}}
components:
  securitySchemes:
    bearerAuth: {type: http, scheme: bearer}
    keyAuth: {type: apiKey, in: query, name: api_key}
`
	_, _, reqs, _, err := openapi.ParseSpec([]byte(spec), "sec")
	require.NoError(t, err)

	byName := map[string]domain.AuthConfig{}
	for _, r := range reqs {
		byName[r.Name] = r.Auth
	}

	assert.Equal(t, domain.AuthBearer, byName["inherits-global"].Type)
	assert.Equal(t, domain.AuthAPIKey, byName["key-in-query"].Type)
	assert.Equal(t, "query", byName["key-in-query"].APIKeyIn)
	assert.Equal(t, "api_key", byName["key-in-query"].APIKeyName)
	assert.Equal(t, domain.AuthNone, byName["public"].Type)
}

func TestParseSpec_QueryOperationImportsAsQUERY(t *testing.T) {
	spec := `
openapi: "3.2.0"
info:
  title: Search API
  version: "1.0.0"
servers:
  - url: https://search.example.com
paths:
  /invoices/search:
    query:
      summary: Search invoices
      requestBody:
        content:
          application/json:
            schema:
              type: object
              properties:
                status: { type: string }
      responses:
        "200":
          description: OK
`
	_, _, reqs, _, err := openapi.ParseSpec([]byte(spec), "search.yaml")
	require.NoError(t, err)
	require.Len(t, reqs, 1)
	assert.Equal(t, domain.MethodQUERY, reqs[0].Method)
	assert.Equal(t, domain.BodyJSON, reqs[0].BodyFormat)
	assert.Equal(t, "Search invoices", reqs[0].Name)
}

func TestExport_QueryRequestsUseOpenAPI32AndRoundTrip(t *testing.T) {
	col := domain.Collection{ID: "c1", Name: "Search API"}
	reqs := []domain.Request{
		{ID: "r1", CollectionID: "c1", Name: "Search invoices", Method: domain.MethodQUERY,
			URL: "https://api.example.com/invoices/search", BodyFormat: domain.BodyJSON, Body: `{"status":"open"}`},
	}

	doc, err := openapi.ExportCollectionOpenAPI31(col, reqs)
	require.NoError(t, err)
	assert.Contains(t, doc, `"openapi": "3.2.0"`)
	assert.Contains(t, doc, `"query"`)

	_, _, imported, _, err := openapi.ParseSpec([]byte(doc), "export")
	require.NoError(t, err)
	require.Len(t, imported, 1)
	assert.Equal(t, domain.MethodQUERY, imported[0].Method)

	plain, err := openapi.ExportCollectionOpenAPI31(col, []domain.Request{
		{ID: "r2", CollectionID: "c1", Name: "List", Method: domain.MethodGET, URL: "https://api.example.com/invoices"},
	})
	require.NoError(t, err)
	assert.Contains(t, plain, `"openapi": "3.1.0"`)
}

const responseSchemaSpec = `
openapi: "3.1.0"
info: { title: Billing, version: "1" }
servers: [{ url: https://api.example.com }]
paths:
  /invoices/{id}:
    get:
      summary: Get invoice
      responses:
        "404":
          description: missing
          content:
            application/json:
              schema: { type: object, properties: { error: { type: string } } }
        "200":
          description: ok
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Invoice"
  /categories:
    get:
      summary: List categories
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema:
                type: array
                items: { $ref: "#/components/schemas/Category" }
  /ping:
    get:
      summary: Ping
      responses:
        "204": { description: no content }
  /legacy:
    get:
      summary: Only default
      responses:
        default:
          description: ok
          content:
            application/problem+json:
              schema: { type: object, properties: { title: { type: string } } }
components:
  schemas:
    Base:
      type: object
      required: [id]
      properties:
        id: { type: string, description: "Invoice id" }
    Invoice:
      allOf:
        - $ref: "#/components/schemas/Base"
        - type: object
          required: [status]
          properties:
            status: { type: string, enum: [draft, open, paid] }
            total: { type: number, format: double }
            note: { type: [string, "null"] }
            lines:
              type: array
              items:
                type: object
                properties:
                  sku: { type: string }
                  qty: { type: integer }
    Category:
      type: object
      properties:
        name: { type: string }
        children:
          type: array
          items: { $ref: "#/components/schemas/Category" }
`

func TestParseSpec_StoresTheSuccessResponseSchema(t *testing.T) {
	_, _, reqs, _, err := openapi.ParseSpec([]byte(responseSchemaSpec), "billing.yaml")
	require.NoError(t, err)

	byName := map[string]domain.Request{}
	for _, r := range reqs {
		byName[r.Name] = r
	}

	var invoice map[string]any
	require.NoError(t, json.Unmarshal([]byte(byName["Get invoice"].ResponseSchema), &invoice))
	assert.Equal(t, "object", invoice["type"])
	assert.ElementsMatch(t, []any{"id", "status"}, invoice["required"], "allOf parts are merged")

	props := invoice["properties"].(map[string]any)
	assert.Contains(t, props, "id")
	assert.Equal(t, "Invoice id", props["id"].(map[string]any)["description"])
	assert.Equal(t, []any{"draft", "open", "paid"}, props["status"].(map[string]any)["enum"])
	assert.Equal(t, "double", props["total"].(map[string]any)["format"])
	assert.Equal(t, true, props["note"].(map[string]any)["nullable"])
	assert.Equal(t, "string", props["note"].(map[string]any)["type"])

	lines := props["lines"].(map[string]any)
	assert.Equal(t, "array", lines["type"])
	assert.Contains(t, lines["items"].(map[string]any)["properties"], "sku")

	assert.Empty(t, byName["Ping"].ResponseSchema, "a 204 has no body schema")

	var legacy map[string]any
	require.NoError(t, json.Unmarshal([]byte(byName["Only default"].ResponseSchema), &legacy))
	assert.Contains(t, legacy["properties"], "title", "falls back to default and +json types")
}

func TestParseSpec_RecursiveResponseSchemaStaysSmall(t *testing.T) {
	_, _, reqs, _, err := openapi.ParseSpec([]byte(responseSchemaSpec), "billing.yaml")
	require.NoError(t, err)

	for _, r := range reqs {
		if r.Name != "List categories" {
			continue
		}

		require.NotEmpty(t, r.ResponseSchema)
		assert.Less(t, len(r.ResponseSchema), 4000, "a self-referencing schema must not blow up")

		var schema map[string]any
		require.NoError(t, json.Unmarshal([]byte(r.ResponseSchema), &schema))
		assert.Equal(t, "array", schema["type"])

		return
	}

	t.Fatal("List categories not imported")
}
