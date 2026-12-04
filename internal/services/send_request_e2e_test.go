package services

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestExecuteRequest_ScriptSendRequestEndToEnd(t *testing.T) {
	var authCalls int

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/token":
			authCalls++
			_, _ = w.Write([]byte(`{"token":"tok-e2e-42"}`))
		case "/data":
			if got := r.Header.Get("Authorization"); got != "Bearer tok-e2e-42" {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"missing token"}`))
				return
			}
			_, _ = w.Write([]byte(`{"ok":true,"echo":"hello"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "send.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })

	exec := httpx.NewExecutor()
	runner := scripting.NewGojaRunner().WithExecutor(exec)
	svc := NewSuite(store, store, store, memSecrets{}, exec, runner, testAdapters())

	req := domain.Request{
		ID:            "req-send-e2e",
		Name:          "Fetch with script token",
		Method:        domain.MethodGET,
		URL:           srv.URL + "/data",
		VerifySSL:     true,
		TimeoutMs:     5000,
		AutoEncodeURL: true,
		PreRequestScript: `
			const res = Tapa.sendRequest({ url: "` + srv.URL + `/token", method: "GET" });
			Tapa.request.setHeader("Authorization", "Bearer " + res.json().token);
		`,
		TestScript: `
			Tapa.test("main request succeeded", () => {
				Tapa.expect(Tapa.response.status).toBe(200);
				Tapa.expect(Tapa.response.json().ok).toBe(true);
			});
			pm.sendRequest("` + srv.URL + `/token", (err, res) => {
				Tapa.test("pm.sendRequest callback succeeded", () => {
					Tapa.expect(err).toBeNull();
					Tapa.expect(res.code).toBe(200);
					Tapa.expect(res.json().token).toBe("tok-e2e-42");
				});
			});
		`,
	}

	res, err := svc.ExecuteRequest(ctx, req, "", "run-1")
	require.NoError(t, err)
	assert.Equal(t, 200, res.StatusCode)
	assert.Equal(t, 2, authCalls, "expected one call from Tapa.sendRequest and one from pm.sendRequest")
	require.Len(t, res.ScriptOutput.Assertions, 2)
	for _, a := range res.ScriptOutput.Assertions {
		assert.True(t, a.Passed, "assertion %q failed: %s", a.Name, a.Error)
	}
}
