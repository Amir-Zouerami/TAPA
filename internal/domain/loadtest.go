package domain

import "time"

// LoadTestThresholds defines optional pass/fail SLA rules checked live and at the end of a run.
// Pointer fields distinguish "not configured" (nil) from an explicit zero (e.g. 0% error rate).
type LoadTestThresholds struct {
	MaxErrorRatePct *float64 `json:"maxErrorRatePct,omitempty"`
	MaxP95Ms        *float64 `json:"maxP95Ms,omitempty"`
	MaxP99Ms        *float64 `json:"maxP99Ms,omitempty"`
	MinRPS          *float64 `json:"minRps,omitempty"`
}

// LoadTestThresholdResult reports whether one SLA threshold rule passed.
type LoadTestThresholdResult struct {
	Metric string `json:"metric"`
	Target string `json:"target"`
	Actual string `json:"actual"`
	Passed bool   `json:"passed"`
}

// LoadTestBucket captures one time-slice of load test telemetry for live and final charts.
type LoadTestBucket struct {
	OffsetMs  float64 `json:"offsetMs"`
	ActiveVUs int     `json:"activeVUs"`
	Requests  int     `json:"requests"`
	Errors    int     `json:"errors"`
	RPS       float64 `json:"rps"`
	AvgMs     float64 `json:"avgMs"`
	P95Ms     float64 `json:"p95Ms"`
	Bytes     int64   `json:"bytes"`
}

// LoadTestHistogramBucket counts sampled response latencies within [MinMs, MaxMs).
type LoadTestHistogramBucket struct {
	Label string  `json:"label"`
	MinMs float64 `json:"minMs"`
	MaxMs float64 `json:"maxMs"`
	Count int     `json:"count"`
}

// LoadTestConfig configures a concurrent HTTP virtual-user load test.
type LoadTestConfig struct {
	Request           Request             `json:"request"`
	ActiveEnvID       string              `json:"activeEnvId"`
	VirtualUsers      int                 `json:"virtualUsers"`
	DurationSec       int                 `json:"durationSec"`
	Iterations        int                 `json:"iterations"`
	RampUpSec         int                 `json:"rampUpSec,omitempty"`
	WarmupSec         int                 `json:"warmupSec,omitempty"`
	ThinkTimeMs       int                 `json:"thinkTimeMs,omitempty"`
	ThinkTimeJitterMs int                 `json:"thinkTimeJitterMs,omitempty"`
	MaxRPS            float64             `json:"maxRps,omitempty"`
	Thresholds        *LoadTestThresholds `json:"thresholds,omitempty"`
}

// LoadTestReport summarizes throughput, status distribution, latency percentiles, time-series
// buckets, latency histogram, grouped errors, and SLA threshold evaluations.
type LoadTestReport struct {
	TotalRequests int                       `json:"totalRequests"`
	SuccessCount  int                       `json:"successCount"`
	ErrorCount    int                       `json:"errorCount"`
	ErrorRatePct  float64                   `json:"errorRatePct"`
	ElapsedMs     float64                   `json:"elapsedMs"`
	RPS           float64                   `json:"rps"`
	TotalBytes    int64                     `json:"totalBytes"`
	BytesPerSec   float64                   `json:"bytesPerSec"`
	MinMs         float64                   `json:"minMs"`
	AvgMs         float64                   `json:"avgMs"`
	P50Ms         float64                   `json:"p50Ms"`
	P90Ms         float64                   `json:"p90Ms"`
	P95Ms         float64                   `json:"p95Ms"`
	P99Ms         float64                   `json:"p99Ms"`
	P999Ms        float64                   `json:"p999Ms"`
	MaxMs         float64                   `json:"maxMs"`
	StatusCounts  map[string]int            `json:"statusCounts"`
	ErrorCounts   map[string]int            `json:"errorCounts"`
	ErrorPayloads map[string]string         `json:"errorPayloads"`
	SampleErrors  []string                  `json:"sampleErrors"`
	Timeline      []LoadTestBucket          `json:"timeline"`
	Histogram     []LoadTestHistogramBucket `json:"histogram"`
	Thresholds    []LoadTestThresholdResult `json:"thresholds"`
	ActiveVUs     int                       `json:"activeVUs"`
	WarmupActive  bool                      `json:"warmupActive,omitempty"`
	Done          bool                      `json:"done"`
	ProgressPct   float64                   `json:"progressPct"`
}

// LoadTestProgressEvent streams live LoadTestReport snapshots over the desktop event bridge.
type LoadTestProgressEvent struct {
	ExecutionID string         `json:"executionId"`
	Report      LoadTestReport `json:"report"`
}

// SavedLoadTestReport persists a named load test report (and its config) for future comparison.
type SavedLoadTestReport struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	RequestID   string         `json:"requestId,omitempty"`
	RequestName string         `json:"requestName,omitempty"`
	Method      HTTPMethod     `json:"method,omitempty"`
	URL         string         `json:"url,omitempty"`
	Config      LoadTestConfig `json:"config"`
	Report      LoadTestReport `json:"report"`
	CreatedAt   time.Time      `json:"createdAt"`
}
