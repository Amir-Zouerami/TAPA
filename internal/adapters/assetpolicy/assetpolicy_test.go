package assetpolicy_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/assetpolicy"
)

func header(t *testing.T, path string) string {
	t.Helper()

	h := assetpolicy.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))

	return rec.Header().Get("Content-Security-Policy")
}

func TestAppDocumentsGetPolicy(t *testing.T) {
	got := header(t, "/")
	if !strings.Contains(got, "script-src 'self'") || strings.Contains(got, "unsafe-eval") {
		t.Fatalf("unexpected policy: %q", got)
	}
}

func TestVisualizerKeepsItsOwnPolicy(t *testing.T) {
	if got := header(t, assetpolicy.VisualizerPath); got != "" {
		t.Fatalf("visualizer must not get the app policy, got %q", got)
	}
}
