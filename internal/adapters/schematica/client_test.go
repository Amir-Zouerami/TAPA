package schematica_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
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

func TestClient_HealthAndProjects(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer test-tok", r.Header.Get("Authorization"))
		switch r.URL.Path {
		case "/api/health":
			w.WriteHeader(http.StatusOK)
		case "/api/projects":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[{"id":"p1","name":"Core API","endpointCount":4}]`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := schematica.NewClient()
	ok, err := client.CheckHealth(context.Background(), srv.URL, "test-tok")
	require.NoError(t, err)
	assert.True(t, ok)

	projects, err := client.ListProjects(context.Background(), srv.URL, "test-tok")
	require.NoError(t, err)
	require.Len(t, projects, 1)
	assert.Equal(t, "Core API", projects[0].Name)
}

func TestClient_PushExampleFeedbackScrubsSensitiveHeaders(t *testing.T) {
	var got struct {
		Headers []domain.KeyValue `json:"headers"`
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()

	err := schematica.NewClient().PushExampleFeedback(context.Background(), srv.URL, "p1", "e1", "tok", domain.RequestExample{
		Name: "ok",
		Headers: []domain.KeyValue{
			{Key: "X-Auth-Token", Value: "s3cret"},
			{Key: "Proxy-Authorization", Value: "Basic abc"},
			{Key: "Content-Type", Value: "application/json"},
		},
	})
	require.NoError(t, err)
	require.Len(t, got.Headers, 3)
	assert.NotEqual(t, "s3cret", got.Headers[0].Value)
	assert.NotEqual(t, "Basic abc", got.Headers[1].Value)
	assert.Equal(t, "application/json", got.Headers[2].Value)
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
