package mockserver_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/mockserver"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestMockServer_MatchesSavedExamples(t *testing.T) {
	srv := mockserver.New()
	reqs := []domain.Request{
		{
			ID:     "req-1",
			Method: domain.MethodGET,
			URL:    "{{baseUrl}}/users/:id",
		},
		{
			ID:     "req-2",
			Method: domain.MethodPOST,
			URL:    "https://{{apiHost}}/orders/{orderId}?expand=all",
		},
	}
	examples := []domain.RequestExample{
		{
			ID:         "ex-1",
			RequestID:  "req-1",
			Name:       "User Found",
			StatusCode: 200,
			Headers:    []domain.KeyValue{{ID: "h1", Key: "Content-Type", Value: "application/json", Enabled: true}},
			Body:       `{"id":42,"name":"Amir"}`,
		},
		{
			ID:         "ex-2",
			RequestID:  "req-2",
			Name:       "Order Created",
			StatusCode: 201,
			Body:       `{"created":true}`,
		},
	}

	status, err := srv.Start(0, reqs, examples)
	require.NoError(t, err)
	defer func() { _ = srv.Stop(context.Background()) }()

	assert.True(t, status.Running)
	assert.Equal(t, 2, status.RouteCount)

	resp, err := http.Get(status.BaseURL + "/users/42")
	require.NoError(t, err)
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	assert.Equal(t, 200, resp.StatusCode)
	assert.JSONEq(t, `{"id":42,"name":"Amir"}`, string(body))

	postResp, err := http.Post(status.BaseURL+"/orders/ord-99", "application/json", nil)
	require.NoError(t, err)
	defer postResp.Body.Close()
	assert.Equal(t, 201, postResp.StatusCode)

	assert.Len(t, srv.Status().Logs, 2)
}

func startMock(t *testing.T, opts mockserver.Options, reqs []domain.Request, exs []domain.RequestExample) (*mockserver.Server, string) {
	t.Helper()

	srv := mockserver.New()
	status, err := srv.StartWithOptions(0, reqs, exs, opts)
	require.NoError(t, err)
	t.Cleanup(func() { _ = srv.Stop(context.Background()) })

	return srv, status.BaseURL
}

func TestMockServer_RepeatedHeadersAndInvalidStatus(t *testing.T) {
	reqs := []domain.Request{
		{ID: "a", Method: domain.MethodGET, URL: "/cookies"},
		{ID: "b", Method: domain.MethodGET, URL: "/bad"},
	}
	exs := []domain.RequestExample{
		{ID: "ea", RequestID: "a", StatusCode: 200, Body: "ok", Headers: []domain.KeyValue{
			{Key: "Set-Cookie", Value: "a=1", Enabled: true},
			{Key: "set-cookie", Value: "b=2", Enabled: true},
			{Key: "X-Off", Value: "no", Enabled: false},
		}},
		{ID: "eb", RequestID: "b", StatusCode: 1000},
	}
	_, base := startMock(t, mockserver.Options{CORS: true}, reqs, exs)

	resp, err := http.Get(base + "/cookies")
	require.NoError(t, err)
	resp.Body.Close()
	assert.Equal(t, []string{"a=1", "b=2"}, resp.Header.Values("Set-Cookie"))
	assert.Empty(t, resp.Header.Get("X-Off"))

	resp, err = http.Get(base + "/bad")
	require.NoError(t, err)
	resp.Body.Close()
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestMockServer_HeadFallbackOptionsAndCORS(t *testing.T) {
	reqs := []domain.Request{{ID: "a", Method: domain.MethodGET, URL: "/thing"}}
	exs := []domain.RequestExample{{ID: "ea", RequestID: "a", StatusCode: 200, Body: "payload"}}
	_, base := startMock(t, mockserver.Options{CORS: true}, reqs, exs)

	head, err := http.Head(base + "/thing")
	require.NoError(t, err)
	head.Body.Close()
	assert.Equal(t, 200, head.StatusCode)

	preflight := func(path string) *http.Response {
		req, _ := http.NewRequest(http.MethodOptions, base+path, nil)
		req.Header.Set("Access-Control-Request-Private-Network", "true")
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		resp.Body.Close()
		return resp
	}

	known := preflight("/thing")
	assert.Equal(t, http.StatusNoContent, known.StatusCode)
	assert.Equal(t, "true", known.Header.Get("Access-Control-Allow-Private-Network"))
	assert.Equal(t, "*", known.Header.Get("Access-Control-Allow-Origin"))

	assert.Equal(t, http.StatusNotFound, preflight("/nothing").StatusCode)
}

func TestMockServer_CORSOptOut(t *testing.T) {
	reqs := []domain.Request{{ID: "a", Method: domain.MethodGET, URL: "/thing"}}
	exs := []domain.RequestExample{{ID: "ea", RequestID: "a", StatusCode: 200}}
	_, base := startMock(t, mockserver.Options{}, reqs, exs)

	resp, err := http.Get(base + "/thing")
	require.NoError(t, err)
	resp.Body.Close()
	assert.Empty(t, resp.Header.Get("Access-Control-Allow-Origin"))
}

func TestMockServer_LogsBoundedNewestFirstAndResetOnRestart(t *testing.T) {
	reqs := []domain.Request{{ID: "a", Method: domain.MethodGET, URL: "/n/:i"}}
	exs := []domain.RequestExample{{ID: "ea", RequestID: "a", StatusCode: 200}}
	srv, base := startMock(t, mockserver.Options{}, reqs, exs)

	for i := 0; i < 230; i++ {
		resp, err := http.Get(fmt.Sprintf("%s/n/%d", base, i))
		require.NoError(t, err)
		resp.Body.Close()
	}

	logs := srv.Status().Logs
	require.Len(t, logs, 200)
	assert.Equal(t, "/n/229", logs[0].Path)
	assert.Equal(t, "/n/30", logs[199].Path)

	_, err := srv.Start(0, reqs, exs)
	require.NoError(t, err)
	assert.Empty(t, srv.Status().Logs)
}

func TestMockServer_ConcurrentRequests(t *testing.T) {
	reqs := []domain.Request{{ID: "a", Method: domain.MethodGET, URL: "/x"}}
	exs := []domain.RequestExample{{ID: "ea", RequestID: "a", StatusCode: 200}}
	srv, base := startMock(t, mockserver.Options{CORS: true}, reqs, exs)

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp, err := http.Get(base + "/x")
			if err == nil {
				resp.Body.Close()
			}
			_ = srv.Status()
		}()
	}
	wg.Wait()

	assert.Len(t, srv.Status().Logs, 20)
}
