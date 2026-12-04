package services

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/junit"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// builderBlock is what the visual test builder writes into a request's test script (the format is
// owned by frontend/src/shared/lib/testBuilder.ts; its own tests pin the generator).
const builderBlock = `// >>> TAPA tests (written by the test builder; the builder reads this block back)
// @test {"name":"","enabled":true,"target":{"kind":"status"},"operator":"equals","value":"201"}
Tapa.test("status equals 201", () => {
  Tapa.expect(Tapa.response.status).toBe(201);
});
// @test {"name":"total matches","enabled":true,"target":{"kind":"body","path":"total"},"operator":"equals","value":"15"}
Tapa.test("total matches", () => {
  Tapa.expect(Tapa.response.json()?.total).toBe(15);
});
// @test {"name":"content type","enabled":true,"target":{"kind":"header","name":"Content-Type"},"operator":"contains","value":"json"}
Tapa.test("content type", () => {
  Tapa.expect(Tapa.response.headers["content-type"]).toContain("json");
});
// <<< TAPA tests
`

func TestCollectionRun_RunsBuilderTestsAndReportsFailuresWithDiffs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK) // not 201: the status test must fail
		_, _ = w.Write([]byte(`{"total": 15}`))
	}))
	defer srv.Close()

	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "r.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })

	svc := NewSuite(store, store, store, memSecrets{}, httpx.NewExecutor(), scripting.NewGojaRunner(), testAdapters())

	_, err = svc.SaveCollection(ctx, domain.Collection{ID: "c1", Name: "Billing"})
	require.NoError(t, err)

	_, err = svc.SaveRequest(ctx, domain.Request{
		ID: "r1", CollectionID: "c1", Name: "Create invoice", Method: domain.MethodPOST,
		URL: srv.URL, TestScript: builderBlock, VerifySSL: true, TimeoutMs: 5000, AutoEncodeURL: true,
	})
	require.NoError(t, err)

	report, err := svc.RunCollection(ctx, "c1", "")
	require.NoError(t, err)

	require.Len(t, report.Items, 1)
	item := report.Items[0]
	require.Empty(t, item.Error)
	assert.Equal(t, 2, item.PassedAssertions)
	assert.Equal(t, 1, item.FailedAssertions)
	assert.Equal(t, 1, report.FailedAssertions)

	var failed domain.AssertionResult

	for _, a := range item.Assertions {
		if !a.Passed {
			failed = a
		}
	}

	assert.Equal(t, "status equals 201", failed.Name)
	assert.Contains(t, failed.Error, "expected 200 to be 201")
	assert.Equal(t, "201", failed.Expected)
	assert.Equal(t, "200", failed.Actual)

	xml, err := junit.Render(report)
	require.NoError(t, err)
	text := string(xml)
	assert.Contains(t, text, `failures="1"`)
	assert.Contains(t, text, `name="status equals 201"`)
	assert.Contains(t, text, "Expected: 201")
	assert.Equal(t, 1, strings.Count(text, "<failure"), "only the failing test is a failure")
}
