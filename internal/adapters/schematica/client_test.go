package schematica_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/schematica"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestDiffRequests(t *testing.T) {
	local := []domain.Request{
		{Name: "List", Method: domain.MethodGET, URL: "{{baseUrl}}/items", LifecycleStatus: "Published"},
		{Name: "Old", Method: domain.MethodDELETE, URL: "{{baseUrl}}/old"},
	}
	remote := []domain.Request{
		{Name: "List", Method: domain.MethodGET, URL: "{{baseUrl}}/items", LifecycleStatus: "Deprecated"},
		{Name: "Create", Method: domain.MethodPOST, URL: "{{baseUrl}}/items"},
	}

	diffs := schematica.DiffRequests(local, remote)
	require.Len(t, diffs, 3)

	kinds := map[string]string{}
	for _, d := range diffs {
		kinds[d.Method+" "+d.Path] = d.Kind
	}
	assert.Equal(t, "changed", kinds["GET {{baseUrl}}/items"])
	assert.Equal(t, "added", kinds["POST {{baseUrl}}/items"])
	assert.Equal(t, "removed", kinds["DELETE {{baseUrl}}/old"])
}

// server answers like Schematica 3 and records what it was asked.
func server(t *testing.T, routes map[string]http.HandlerFunc) *httptest.Server {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer test-tok", r.Header.Get("Authorization"))

		if handler, ok := routes[r.Method+" "+r.URL.Path]; ok {
			handler(w, r)
			return
		}

		http.Error(w, `{"message":"There is no such address: `+r.Method+" "+r.URL.Path+`."}`, http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)

	return srv
}

func writeJSON(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(body))
}

func healthy(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, `{"status":"ok","service":"Schematica","version":"3.1.0"}`)
}

func TestClient_CheckHealth(t *testing.T) {
	ctx := context.Background()

	t.Run("accepts a Schematica 3 server and the token", func(t *testing.T) {
		srv := server(t, map[string]http.HandlerFunc{
			"GET /api/v3/health":  healthy,
			"GET /api/v3/auth/me": func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, `{"id":"u1"}`) },
		})

		ok, err := schematica.NewClient().CheckHealth(ctx, srv.URL, "test-tok")
		require.NoError(t, err)
		assert.True(t, ok)
	})

	t.Run("says when the token is not accepted", func(t *testing.T) {
		srv := server(t, map[string]http.HandlerFunc{
			"GET /api/v3/health":  healthy,
			"GET /api/v3/auth/me": func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) },
		})

		ok, err := schematica.NewClient().CheckHealth(ctx, srv.URL, "test-tok")
		require.Error(t, err)
		assert.False(t, ok)
		assert.Contains(t, err.Error(), "did not accept the token")
	})

	t.Run("says when the address is not a Schematica server", func(t *testing.T) {
		srv := server(t, map[string]http.HandlerFunc{
			"GET /api/v3/health": func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, `{"status":"ok","service":"Other"}`) },
		})

		ok, err := schematica.NewClient().CheckHealth(ctx, srv.URL, "test-tok")
		require.Error(t, err)
		assert.False(t, ok)
		assert.Contains(t, err.Error(), "not as a Schematica server")
	})

	t.Run("says when the server is older than version 3", func(t *testing.T) {
		srv := server(t, nil)

		ok, err := schematica.NewClient().CheckHealth(ctx, srv.URL, "test-tok")
		require.Error(t, err)
		assert.False(t, ok)
		assert.Contains(t, err.Error(), "Schematica 3")
	})
}

func TestClient_ListProjectsReadsEveryPage(t *testing.T) {
	var pages []string

	srv := server(t, map[string]http.HandlerFunc{
		"GET /api/v3/projects": func(w http.ResponseWriter, r *http.Request) {
			page := r.URL.Query().Get("page")
			pages = append(pages, page)
			assert.Equal(t, "100", r.URL.Query().Get("pageSize"))

			if page == "1" {
				writeJSON(w, `{"items":[{"id":"p1","name":"Core API","description":"Money","operationCount":12}],"meta":{"page":1,"totalPages":2}}`)
				return
			}

			writeJSON(w, `{"items":[{"id":"p2","name":"Ledger","description":null}],"meta":{"page":2,"totalPages":2}}`)
		},
	})

	projects, err := schematica.NewClient().ListProjects(context.Background(), srv.URL, "test-tok")
	require.NoError(t, err)
	assert.Equal(t, []string{"1", "2"}, pages)
	require.Len(t, projects, 2)
	assert.Equal(t, domain.SchematicaProject{ID: "p1", Name: "Core API", Description: "Money", SpecURL: "/api/v3/projects/p1/api-document", EndpointCount: 12}, projects[0])
	assert.Equal(t, "", projects[1].Description)
}

const petstore = `{
  "openapi": "3.1.0",
  "info": {"title": "Pet Shop", "version": "1"},
  "servers": [{"url": "https://api.petshop.example/v2"}],
  "paths": {
    "/pets/{petId}": {"get": {"summary": "Get a pet", "tags": ["Pets"], "parameters": [{"name": "petId", "in": "path", "required": true, "schema": {"type": "string"}}], "responses": {"200": {"description": "ok"}}}},
    "/pets": {"post": {"summary": "Add a pet", "responses": {"201": {"description": "made"}}}}
  }
}`

func TestClient_PullProjectContractNamesEachEndpoint(t *testing.T) {
	srv := server(t, map[string]http.HandlerFunc{
		"GET /api/v3/projects/p1/api-document": func(w http.ResponseWriter, _ *http.Request) {
			raw, err := json.Marshal(map[string]any{"revision": 3, "rawDocument": json.RawMessage(petstore)})
			require.NoError(t, err)
			writeJSON(w, string(raw))
		},
	})

	col, _, reqs, env, err := schematica.NewClient().PullProjectContract(context.Background(), srv.URL, "p1", "test-tok")
	require.NoError(t, err)
	assert.Equal(t, "Pet Shop", col.Name)
	require.NotNil(t, env)
	require.Len(t, reqs, 2)

	ids := map[string]string{}
	for _, r := range reqs {
		ids[r.Name] = r.SchematicaEndpointID
	}

	assert.Equal(t, "GET /pets/{petId}", ids["Get a pet"])
	assert.Equal(t, "POST /pets", ids["Add a pet"])
}

func TestClient_PullProjectContractSaysWhenThereIsNoDocument(t *testing.T) {
	srv := server(t, map[string]http.HandlerFunc{
		"GET /api/v3/projects/p1/api-document": func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, `{"message":"This project has no API document yet. Import one first."}`, http.StatusNotFound)
		},
	})

	_, _, _, _, err := schematica.NewClient().PullProjectContract(context.Background(), srv.URL, "p1", "test-tok")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "HTTP 404")
	assert.Contains(t, err.Error(), "no API document yet")
}

func TestClient_NotesAreTheCommentsOfAnOperation(t *testing.T) {
	var asked url.Values

	var posted map[string]string

	srv := server(t, map[string]http.HandlerFunc{
		"GET /api/v3/projects/p1/comments": func(w http.ResponseWriter, r *http.Request) {
			asked = r.URL.Query()
			writeJSON(w, `{"items":[{"id":"t1","body":"check the price","author":{"displayName":"Olive","email":null},"createdAt":"2026-06-01T10:00:00.000Z"}]}`)
		},
		"POST /api/v3/projects/p1/comments": func(w http.ResponseWriter, r *http.Request) {
			require.NoError(t, json.NewDecoder(r.Body).Decode(&posted))
			w.WriteHeader(http.StatusCreated)
			writeJSON(w, `{"id":"t2","body":"looks good","author":{"displayName":"Me"},"createdAt":"2026-06-02T10:00:00.000Z"}`)
		},
	})
	client := schematica.NewClient()

	notes, err := client.ListNotes(context.Background(), srv.URL, "p1", "GET /pets/{petId}", "test-tok")
	require.NoError(t, err)
	require.Len(t, notes, 1)
	assert.Equal(t, "Olive", notes[0].Author)
	assert.Equal(t, "check the price", notes[0].Body)
	assert.Equal(t, "api_operation", asked.Get("kind"))
	assert.Equal(t, "GET", asked.Get("method"))
	assert.Equal(t, "/pets/{petId}", asked.Get("path"))
	assert.Equal(t, "true", asked.Get("includeResolved"))

	note, err := client.PostNote(context.Background(), srv.URL, "p1", "GET /pets/{petId}", "test-tok", "looks good")
	require.NoError(t, err)
	assert.Equal(t, "t2", note.ID)
	assert.Equal(t, map[string]string{"kind": "api_operation", "method": "GET", "path": "/pets/{petId}", "body": "looks good"}, posted)
}

func TestClient_NotesNeedAnEndpointFromSchematica(t *testing.T) {
	srv := server(t, nil)

	_, err := schematica.NewClient().ListNotes(context.Background(), srv.URL, "p1", "req-123", "test-tok")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "pull the project again")
}

func TestClient_ErrorMappingNamesHostAndBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "project database offline", http.StatusBadGateway)
	}))
	defer srv.Close()

	_, err := schematica.NewClient().ListProjects(context.Background(), srv.URL, "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "HTTP 502")
	assert.Contains(t, err.Error(), "project database offline")
}

func TestClient_RejectsPlainHTTPToRemoteHost(t *testing.T) {
	t.Setenv("TAPA_ALLOW_INSECURE_HTTP", "")

	_, err := schematica.NewClient().ListProjects(context.Background(), "http://schematica.example.com", "tok")
	require.Error(t, err)
}

// pushServer is a Schematica that holds one document at revision 4 and records the writes made to it.
type pushServer struct {
	srv         *httptest.Server
	hasResponse bool
	puts        []map[string]any
	putTags     []string
	created     []map[string]string
	putQuery    url.Values
	forbid      bool
}

func newPushServer(t *testing.T, hasResponse bool) *pushServer {
	t.Helper()

	p := &pushServer{hasResponse: hasResponse}
	revision := 4

	etag := func() string { return `W/"api-document-revision-` + string(rune('0'+revision)) + `"` }

	p.srv = server(t, map[string]http.HandlerFunc{
		"GET /api/v3/projects/p1/api-document": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("ETag", etag())
			writeJSON(w, `{"revision":4,"etag":"`+etag()+`"}`)
		},
		"PUT /api/v3/projects/p1/api-document/operation-responses/get/200/examples": func(w http.ResponseWriter, r *http.Request) {
			if p.forbid {
				http.Error(w, `{"message":"Your role in this project (viewer) does not allow this. Ask an owner for a role that does."}`, http.StatusForbidden)
				return
			}

			if !p.hasResponse {
				http.Error(w, `{"message":"Response was not found for this operation status code."}`, http.StatusNotFound)
				return
			}

			var body map[string]any
			require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			p.puts = append(p.puts, body)
			p.putTags = append(p.putTags, r.Header.Get("If-Match"))
			p.putQuery = r.URL.Query()
			w.Header().Set("ETag", etag())
			writeJSON(w, `{"revision":5}`)
		},
		"POST /api/v3/projects/p1/api-document/operation-responses/get": func(w http.ResponseWriter, r *http.Request) {
			var body map[string]string
			require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			p.created = append(p.created, body)
			assert.Equal(t, etag(), r.Header.Get("If-Match"))

			revision++
			p.hasResponse = true
			w.Header().Set("ETag", etag())
			writeJSON(w, `{"revision":5}`)
		},
	})

	return p
}

func TestClient_PushExampleAddsANamedExampleUnderItsStatusAndMediaType(t *testing.T) {
	p := newPushServer(t, true)

	err := schematica.NewClient().PushExampleFeedback(context.Background(), p.srv.URL, "p1", "GET /pets/{petId}", "test-tok", domain.RequestExample{
		Name:       "found",
		StatusCode: 200,
		Headers:    []domain.KeyValue{{Key: "Content-Type", Value: "application/json; charset=utf-8", Enabled: true}},
		Body:       `{"id":42,"name":"Rex"}`,
	})
	require.NoError(t, err)

	require.Len(t, p.puts, 1)
	assert.Equal(t, "/pets/{petId}", p.putQuery.Get("path"))
	assert.Equal(t, `W/"api-document-revision-4"`, p.putTags[0])
	assert.Equal(t, "application/json", p.puts[0]["mediaType"])
	assert.Equal(t, "found", p.puts[0]["name"])
	assert.Equal(t, map[string]any{"id": float64(42), "name": "Rex"}, p.puts[0]["value"])
	assert.Empty(t, p.created)
}

func TestClient_PushExampleCreatesTheResponseWhenTheEndpointHasNone(t *testing.T) {
	p := newPushServer(t, false)

	err := schematica.NewClient().PushExampleFeedback(context.Background(), p.srv.URL, "p1", "GET /pets/{petId}", "test-tok", domain.RequestExample{
		StatusCode: 200,
		Headers:    []domain.KeyValue{{Key: "Content-Type", Value: "text/plain", Enabled: true}},
		Body:       "plain words",
	})
	require.NoError(t, err)

	require.Len(t, p.created, 1)
	assert.Equal(t, "200", p.created[0]["statusCode"])
	require.Len(t, p.puts, 1)
	// The example is written against the version the new response made.
	assert.Equal(t, `W/"api-document-revision-5"`, p.putTags[0])
	assert.Equal(t, "text/plain", p.puts[0]["mediaType"])
	assert.Equal(t, "plain words", p.puts[0]["value"])
	assert.Equal(t, "TAPA 200", p.puts[0]["name"])
}

func TestClient_PushExampleLeavesCredentialsOut(t *testing.T) {
	p := newPushServer(t, true)

	err := schematica.NewClient().PushExampleFeedback(context.Background(), p.srv.URL, "p1", "GET /pets/{petId}", "test-tok", domain.RequestExample{
		Name:       "login",
		StatusCode: 200,
		Body:       `{"user":"me","access_token":"s3cr3t-value"}`,
	})
	require.NoError(t, err)

	require.Len(t, p.puts, 1)
	assert.NotContains(t, toJSON(t, p.puts[0]), "s3cr3t-value")
}

func TestClient_PushExampleSaysWhyItWasRefused(t *testing.T) {
	p := newPushServer(t, true)
	p.forbid = true

	err := schematica.NewClient().PushExampleFeedback(context.Background(), p.srv.URL, "p1", "GET /pets/{petId}", "test-tok", domain.RequestExample{StatusCode: 200, Body: "{}"})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "HTTP 403")
	assert.Contains(t, err.Error(), "Ask an owner")
}

func TestClient_PushExampleChecksWhatItCanSendBeforeSendingIt(t *testing.T) {
	p := newPushServer(t, true)
	client := schematica.NewClient()

	err := client.PushExampleFeedback(context.Background(), p.srv.URL, "p1", "GET /pets/{petId}", "test-tok", domain.RequestExample{StatusCode: 999})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not a status code")

	err = client.PushExampleFeedback(context.Background(), p.srv.URL, "p1", "req-123", "test-tok", domain.RequestExample{StatusCode: 200})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "pull the project again")
	assert.Empty(t, p.puts)
}

func toJSON(t *testing.T, v any) string {
	t.Helper()

	raw, err := json.Marshal(v)
	require.NoError(t, err)

	return string(raw)
}

func TestClient_PushExampleSaysSomeoneElseEditedWhenTheDocumentMovedOn(t *testing.T) {
	srv := server(t, map[string]http.HandlerFunc{
		"GET /api/v3/projects/p1/api-document": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("ETag", `W/"api-document-revision-4"`)
			writeJSON(w, `{"revision":4}`)
		},
		"PUT /api/v3/projects/p1/api-document/operation-responses/get/200/examples": func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, `{"message":"The API document changed since you loaded it, so this edit was not applied. Reload it and make the change again."}`, http.StatusPreconditionFailed)
		},
	})

	err := schematica.NewClient().PushExampleFeedback(context.Background(), srv.URL, "p1", "GET /pets/{petId}", "test-tok", domain.RequestExample{Name: "ok", StatusCode: 200, Body: "{}"})

	require.ErrorIs(t, err, schematica.ErrDocumentChanged)
	assert.Contains(t, err.Error(), "Someone else edited this API in Schematica")
	assert.Contains(t, err.Error(), "nothing was changed")
}

func TestClient_PushExampleSaysSoWhenTheChangeComesAfterItAddedTheResponse(t *testing.T) {
	revision := 4
	srv := server(t, map[string]http.HandlerFunc{
		"GET /api/v3/projects/p1/api-document": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("ETag", `W/"api-document-revision-4"`)
			writeJSON(w, `{"revision":4}`)
		},
		"PUT /api/v3/projects/p1/api-document/operation-responses/get/202/examples": func(w http.ResponseWriter, _ *http.Request) {
			if revision == 4 {
				http.Error(w, `{"message":"Response was not found for this operation status code."}`, http.StatusNotFound)
				return
			}

			// Someone else edited right after the response was added.
			http.Error(w, `{"message":"The API document changed since you loaded it."}`, http.StatusPreconditionFailed)
		},
		"POST /api/v3/projects/p1/api-document/operation-responses/get": func(w http.ResponseWriter, _ *http.Request) {
			revision = 5
			w.Header().Set("ETag", `W/"api-document-revision-5"`)
			writeJSON(w, `{"revision":5}`)
		},
	})

	err := schematica.NewClient().PushExampleFeedback(context.Background(), srv.URL, "p1", "GET /pets/{petId}", "test-tok", domain.RequestExample{Name: "ok", StatusCode: 202, Body: "{}"})

	require.ErrorIs(t, err, schematica.ErrDocumentChanged)
	assert.Contains(t, err.Error(), "The response for HTTP 202 was already added")
}

func TestClient_ErrorsQuoteTheServersMessageNotItsJSON(t *testing.T) {
	srv := server(t, map[string]http.HandlerFunc{
		"GET /api/v3/projects": func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, `{"statusCode":403,"errorCode":"FORBIDDEN","message":"You do not have access to this project. Ask an owner to give you a role in it.","requestId":"r1"}`, http.StatusForbidden)
		},
	})

	_, err := schematica.NewClient().ListProjects(context.Background(), srv.URL, "test-tok")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "HTTP 403: You do not have access to this project. Ask an owner to give you a role in it.")
	assert.NotContains(t, err.Error(), "errorCode")
}

func TestClient_PushExampleReadsTheMediaTypeWhateverTheHeaderFlagSays(t *testing.T) {
	p := newPushServer(t, true)

	err := schematica.NewClient().PushExampleFeedback(context.Background(), p.srv.URL, "p1", "GET /pets/{petId}", "test-tok", domain.RequestExample{
		Name: "xml", StatusCode: 200, Body: "<a/>",
		// No Enabled flag, as in an example that came from a file.
		Headers: []domain.KeyValue{{Key: "content-type", Value: "application/xml"}},
	})
	require.NoError(t, err)
	require.Len(t, p.puts, 1)
	assert.Equal(t, "application/xml", p.puts[0]["mediaType"])
}

func TestDiffRequests_SeesAChangedFormField(t *testing.T) {
	field := func(key, kind string) domain.MultipartField {
		return domain.MultipartField{Key: key, FieldType: kind, Enabled: true}
	}
	local := []domain.Request{{Name: "Upload", Method: domain.MethodPOST, URL: "{{baseUrl}}/photos", BodyFormat: domain.BodyFormData, FormData: []domain.MultipartField{field("caption", "text")}}}
	same := []domain.Request{{Name: "Upload", Method: domain.MethodPOST, URL: "{{baseUrl}}/photos", BodyFormat: domain.BodyFormData, FormData: []domain.MultipartField{field("caption", "text")}}}
	more := []domain.Request{{Name: "Upload", Method: domain.MethodPOST, URL: "{{baseUrl}}/photos", BodyFormat: domain.BodyFormData, FormData: []domain.MultipartField{field("caption", "text"), field("photo", "file")}}}

	assert.Empty(t, schematica.DiffRequests(local, same))

	diffs := schematica.DiffRequests(local, more)
	require.Len(t, diffs, 1)
	assert.Equal(t, "changed", diffs[0].Kind)
}
