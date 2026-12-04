package services

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestParseRunData_CSV(t *testing.T) {
	rows, err := ParseRunData("\uFEFFid, name ,note\n1,Ann,\"hello, world\"\n\n2,Bob\n")
	require.NoError(t, err)

	assert.Equal(t, []map[string]string{
		{"id": "1", "name": "Ann", "note": "hello, world"},
		{"id": "2", "name": "Bob", "note": ""},
	}, rows)
}

func TestParseRunData_JSON(t *testing.T) {
	rows, err := ParseRunData(`[{"id": 7, "ok": true, "none": null, "tags": ["a","b"], "price": 1.50}, {"id": 8}]`)
	require.NoError(t, err)

	assert.Equal(t, "7", rows[0]["id"])
	assert.Equal(t, "true", rows[0]["ok"])
	assert.Equal(t, "", rows[0]["none"])
	assert.Equal(t, `["a","b"]`, rows[0]["tags"])
	assert.Equal(t, "1.50", rows[0]["price"], "numbers keep their written form")
	assert.Equal(t, "8", rows[1]["id"])

	single, err := ParseRunData(`{"id": 1}`)
	require.NoError(t, err)
	assert.Len(t, single, 1)
}

func TestParseRunData_RejectsBadInput(t *testing.T) {
	for name, raw := range map[string]string{
		"duplicate column": "a,a\n1,2",
		"unnamed column":   "a,\n1,2",
		"not objects":      `[1,2,3]`,
		"broken json":      `[{"a":`,
		"empty key":        `[{"": 1}]`,
		"bare quote":       "a,b\n1,\"unterminated",
		"too many rows":    "a\n" + strings.Repeat("1\n", maxRunDataRows+1),
		"too large":        "a\n" + strings.Repeat("x", maxRunDataBytes+1),
	} {
		_, err := ParseRunData(raw)
		assert.Error(t, err, name)
	}
}

func TestParseRunData_EmptyMeansAPlainRun(t *testing.T) {
	rows, err := ParseRunData("  \n ")
	require.NoError(t, err)
	assert.Nil(t, rows)
}

func TestRunCollectionWithData_EachRowReachesTheServer(t *testing.T) {
	var (
		mu   sync.Mutex
		seen []string
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.URL.Query().Get("user")+"/"+r.Header.Get("X-Row"))
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "r.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })

	svc := NewSuite(store, store, store, memSecrets{}, httpx.NewExecutor(), nil, testAdapters())

	_, err = svc.SaveCollection(ctx, domain.Collection{
		ID: "c1", Name: "C",
		// A collection variable with the same name as a column: the data row must win.
		Variables: []domain.KeyValue{{ID: "v", Key: "user", Value: "from-collection", Enabled: true}},
	})
	require.NoError(t, err)

	for i, name := range []string{"first", "second"} {
		_, err = svc.SaveRequest(ctx, domain.Request{
			ID: "r" + name, CollectionID: "c1", Name: name, Method: domain.MethodGET, Position: i,
			URL:       srv.URL + "/?user={{user}}",
			Headers:   []domain.KeyValue{{ID: "h", Key: "X-Row", Value: "{{row}}", Enabled: true}},
			VerifySSL: true, TimeoutMs: 5000, AutoEncodeURL: true,
		})
		require.NoError(t, err)
	}

	report, err := svc.RunCollectionWithData(ctx, "c1", "", "", "user,row\nann,1\nbob,2\n")
	require.NoError(t, err)

	assert.Equal(t, 2, report.Iterations)
	assert.Equal(t, 4, report.TotalRequests)
	require.Len(t, report.Items, 4)

	var iterations []int
	for _, it := range report.Items {
		iterations = append(iterations, it.Iteration)
		assert.Empty(t, it.Error)
	}

	assert.Equal(t, []int{1, 1, 2, 2}, iterations)

	mu.Lock()
	defer mu.Unlock()
	assert.Equal(t, []string{"ann/1", "ann/1", "bob/2", "bob/2"}, seen)

	// A plain run is unchanged: no iterations, and the collection variable applies.
	plain, err := svc.RunCollection(ctx, "c1", "")
	require.NoError(t, err)
	assert.Zero(t, plain.Iterations)
	assert.Zero(t, plain.Items[0].Iteration)
}
