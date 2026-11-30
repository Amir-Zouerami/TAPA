package loadtest

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestStats_MemoryIsBoundedButTotalsStayExact(t *testing.T) {
	start := time.Now()
	s := newStats(start)

	const n = maxLatencySamples*2 + 17
	for i := 1; i <= n; i++ {
		s.record(float64(i), 200, 128, "", nil)
	}

	rep := s.snapshot(start, start.Add(time.Second), 0, false, true, 100, nil, true)

	assert.Len(t, s.samples, maxLatencySamples, "samples are capped")
	assert.Equal(t, n, rep.TotalRequests)
	assert.Equal(t, n, rep.SuccessCount)
	assert.Equal(t, int64(n)*128, rep.TotalBytes)
	assert.Equal(t, 1.0, rep.MinMs)
	assert.Equal(t, float64(n), rep.MaxMs)
	assert.InDelta(t, float64(n+1)/2, rep.AvgMs, 0.001)
	// A uniform sample keeps the median close to the true one.
	assert.InDelta(t, float64(n)/2, rep.P50Ms, float64(n)*0.02)
	assert.NotEmpty(t, rep.Histogram)
	assert.NotEmpty(t, rep.Timeline)
}
