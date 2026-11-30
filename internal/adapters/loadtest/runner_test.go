package loadtest_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/loadtest"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestRun_IterationsAndPercentiles(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n := hits.Add(1)
		if n%5 == 0 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	exec := httpx.NewExecutor()
	req := domain.Request{
		ID:        "load-1",
		Method:    domain.MethodGET,
		URL:       srv.URL,
		VerifySSL: true,
	}
	report, err := loadtest.Run(context.Background(), exec, req, domain.VariableScope{}, domain.LoadTestConfig{
		VirtualUsers: 4,
		Iterations:   20,
	})
	require.NoError(t, err)
	assert.Equal(t, 20, report.TotalRequests)
	assert.Equal(t, 16, report.SuccessCount)
	assert.Equal(t, 4, report.ErrorCount)
	assert.InDelta(t, 20.0, report.ErrorRatePct, 0.1)
	assert.Greater(t, report.RPS, 0.0)
	assert.GreaterOrEqual(t, report.P95Ms, report.P50Ms)
	assert.GreaterOrEqual(t, report.P99Ms, report.P95Ms)
	assert.Equal(t, 16, report.StatusCounts["200"])
	assert.Equal(t, 4, report.StatusCounts["500"])
}
