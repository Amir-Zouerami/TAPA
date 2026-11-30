package loadtest

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

type fakeExec struct {
	hits atomic.Int64
	fn   func(ctx context.Context) (domain.ExecutionResult, error)
}

func (f *fakeExec) Execute(ctx context.Context, _ domain.Request, _ domain.VariableScope) (domain.ExecutionResult, error) {
	f.hits.Add(1)
	if f.fn != nil {
		return f.fn(ctx)
	}
	return domain.ExecutionResult{StatusCode: 200, SizeBytes: 64}, nil
}

func TestRunWithProgress_StreamsSnapshotsAndMarksDone(t *testing.T) {
	exec := &fakeExec{
		fn: func(ctx context.Context) (domain.ExecutionResult, error) {
			select {
			case <-ctx.Done():
				return domain.ExecutionResult{}, ctx.Err()
			case <-time.After(15 * time.Millisecond):
				return domain.ExecutionResult{StatusCode: 200, SizeBytes: 100}, nil
			}
		},
	}

	var mu sync.Mutex
	var events []domain.LoadTestReport

	rep, err := RunWithProgress(
		context.Background(),
		exec,
		domain.Request{Method: domain.MethodGET, URL: "http://example.test"},
		domain.VariableScope{},
		domain.LoadTestConfig{VirtualUsers: 2, DurationSec: 1},
		func(snap domain.LoadTestReport) {
			mu.Lock()
			events = append(events, snap)
			mu.Unlock()
		},
	)
	require.NoError(t, err)
	assert.True(t, rep.Done)
	assert.Equal(t, 100.0, rep.ProgressPct)
	assert.Greater(t, rep.TotalRequests, 0)
	assert.Greater(t, rep.TotalBytes, int64(0))
	assert.NotEmpty(t, rep.Timeline)
	assert.NotEmpty(t, rep.Histogram)

	mu.Lock()
	defer mu.Unlock()
	require.GreaterOrEqual(t, len(events), 2, "should emit intermediate ticks plus final snapshot")
	assert.False(t, events[0].Done, "early snapshot must not be marked done")
	assert.True(t, events[len(events)-1].Done, "final snapshot must be marked done")
}

func TestClassifyErrorAndThresholds(t *testing.T) {
	assert.Equal(t, "timeout", classifyError(errors.New("context deadline exceeded"), 0))
	assert.Equal(t, "dns", classifyError(errors.New("dial tcp: lookup bad.invalid: no such host"), 0))
	assert.Equal(t, "tls", classifyError(errors.New("x509: certificate signed by unknown authority"), 0))
	assert.Equal(t, "connection", classifyError(errors.New("connection refused"), 0))
	assert.Equal(t, "HTTP 503", classifyError(nil, 503))
	assert.Equal(t, "HTTP 404", classifyError(nil, 404))

	maxErr := 1.0
	maxP95 := 100.0
	minRPS := 50.0
	res := evaluateThresholds(domain.LoadTestReport{
		TotalRequests: 100,
		ErrorRatePct:  2.5,
		P95Ms:         80,
		RPS:           120,
	}, &domain.LoadTestThresholds{
		MaxErrorRatePct: &maxErr,
		MaxP95Ms:        &maxP95,
		MinRPS:          &minRPS,
	})
	require.Len(t, res, 3)
	assert.False(t, res[0].Passed) // error rate 2.5% > 1%
	assert.True(t, res[1].Passed)  // p95 80 <= 100
	assert.True(t, res[2].Passed)  // rps 120 >= 50
}

func TestRunWithProgress_RespectsRPSCapAndIterations(t *testing.T) {
	exec := &fakeExec{}
	start := time.Now()
	rep, err := RunWithProgress(
		context.Background(),
		exec,
		domain.Request{Method: domain.MethodGET, URL: "http://example.test"},
		domain.VariableScope{},
		domain.LoadTestConfig{
			VirtualUsers: 4,
			Iterations:   6,
			MaxRPS:       20, // ~50ms spacing -> 6 requests take >= ~200ms
		},
		nil,
	)
	require.NoError(t, err)
	assert.Equal(t, 6, rep.TotalRequests)
	assert.GreaterOrEqual(t, time.Since(start), 180*time.Millisecond)
}

func TestStats_CapturesFirstNonEmptyErrorPayloadPerStatus(t *testing.T) {
	start := time.Now()
	s := newStats(start)

	s.record(10, 500, 0, "", nil)                         // empty body skipped
	s.record(12, 500, 20, `{"error":"first boom"}`, nil)  // captured
	s.record(15, 500, 20, `{"error":"second boom"}`, nil) // ignored (already have 500)
	s.record(11, 404, 15, `{"error":"not found"}`, nil)   // captured separately
	s.record(9, 200, 10, `{"ok":true}`, nil)              // success ignored

	rep := s.snapshot(start, start.Add(time.Second), 0, false, true, 100, nil, true)
	assert.Contains(t, rep.ErrorPayloads["500"], "first boom")
	assert.NotContains(t, rep.ErrorPayloads["500"], "second boom")
	assert.Contains(t, rep.ErrorPayloads["404"], "not found")
	assert.NotContains(t, rep.ErrorPayloads, "200")
}
