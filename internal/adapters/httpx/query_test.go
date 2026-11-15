package httpx

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestExecutor_QUERYMethodSendsBodyAndPreserves307(t *testing.T) {
	var seenMethod, seenBody string
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenMethod = r.Method
		b, _ := io.ReadAll(r.Body)
		seenBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"hits":1}`))
	}))
	defer target.Close()

	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/search", http.StatusTemporaryRedirect)
	}))
	defer redirect.Close()

	exec := NewExecutor()
	defer exec.Close()

	req := domain.Request{
		ID:              "q1",
		Method:          domain.MethodQUERY,
		URL:             redirect.URL + "/search",
		BodyFormat:      domain.BodyJSON,
		Body:            `{"filter":"active"}`,
		FollowRedirects: true,
		MaxRedirects:    5,
		TimeoutMs:       5000,
	}

	res, err := exec.Execute(context.Background(), req, domain.VariableScope{})
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.Equal(t, "QUERY", seenMethod)
	assert.JSONEq(t, `{"filter":"active"}`, seenBody)
}

func TestCodegen_QUERYEmitsCurlFlag(t *testing.T) {
	req := domain.Request{
		Method:     domain.MethodQUERY,
		URL:        "https://api.example.com/search",
		BodyFormat: domain.BodyJSON,
		Body:       `{"q":"hello"}`,
	}

	curl, err := GenerateCodeSnippet("curl", req, domain.VariableScope{})
	require.NoError(t, err)
	assert.Contains(t, curl, "-X QUERY")
	assert.Contains(t, curl, `{"q":"hello"}`)
}
