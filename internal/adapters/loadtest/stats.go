package loadtest

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"net"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

const (
	maxSampleErrors    = 10
	maxErrorPayloadLen = 2048
	maxTimelineBuckets = 300
	maxLatencySamples  = 100_000
	maxBucketSamples   = 4_000
)

var histogramBounds = []struct {
	label string
	minMs float64
	maxMs float64
}{
	{"0–10ms", 0, 10},
	{"10–25ms", 10, 25},
	{"25–50ms", 25, 50},
	{"50–100ms", 50, 100},
	{"100–250ms", 100, 250},
	{"250–500ms", 250, 500},
	{"500ms–1s", 500, 1000},
	{"1–2.5s", 1000, 2500},
	{"2.5–5s", 2500, 5000},
	{"5s+", 5000, math.MaxFloat64},
}

// stats accumulates results from concurrent virtual users and tracks per-tick timeline buckets.
type stats struct {
	mu sync.Mutex

	total, success, failed int
	totalBytes             int64
	statusCounts           map[string]int
	errorCounts            map[string]int
	errorPayloads          map[string]string
	sampleErrors           []string

	minMs, maxMs, sumMs float64
	samples             []float64

	// Current un-flushed time-series bucket.
	bucketStart   time.Time
	bucketReqs    int
	bucketErrs    int
	bucketSumMs   float64
	bucketBytes   int64
	bucketSamples []float64

	timeline []domain.LoadTestBucket
}

func newStats(start time.Time) *stats {
	return &stats{
		statusCounts:  make(map[string]int),
		errorCounts:   make(map[string]int),
		errorPayloads: make(map[string]string),
		sampleErrors:  make([]string, 0),
		bucketStart:   start,
	}
}

func (s *stats) reset(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.total = 0
	s.success = 0
	s.failed = 0
	s.totalBytes = 0
	clear(s.statusCounts)
	clear(s.errorCounts)
	clear(s.errorPayloads)
	s.sampleErrors = s.sampleErrors[:0]
	s.minMs = 0
	s.maxMs = 0
	s.sumMs = 0
	s.samples = s.samples[:0]

	s.bucketStart = now
	s.bucketReqs = 0
	s.bucketErrs = 0
	s.bucketSumMs = 0
	s.bucketBytes = 0
	s.bucketSamples = s.bucketSamples[:0]
	s.timeline = s.timeline[:0]
}

func (s *stats) record(elapsedMs float64, statusCode int, respBytes int64, respBody string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.total++
	s.sumMs += elapsedMs
	s.totalBytes += respBytes

	if s.total == 1 || elapsedMs < s.minMs {
		s.minMs = elapsedMs
	}
	if elapsedMs > s.maxMs {
		s.maxMs = elapsedMs
	}

	s.sample(elapsedMs)

	s.bucketReqs++
	s.bucketSumMs += elapsedMs
	s.bucketBytes += respBytes
	if len(s.bucketSamples) < maxBucketSamples {
		s.bucketSamples = append(s.bucketSamples, elapsedMs)
	}

	if err != nil {
		s.failed++
		s.bucketErrs++
		s.errorCounts[classifyError(err, 0)]++
		if len(s.sampleErrors) < maxSampleErrors {
			s.sampleErrors = append(s.sampleErrors, err.Error())
		}
		return
	}

	code := strconv.Itoa(statusCode)
	s.statusCounts[code]++

	if statusCode >= 200 && statusCode < 400 {
		s.success++
	} else {
		s.failed++
		s.bucketErrs++
		s.errorCounts[classifyError(nil, statusCode)]++
		if statusCode >= 400 && strings.TrimSpace(respBody) != "" {
			if _, exists := s.errorPayloads[code]; !exists {
				s.errorPayloads[code] = clipErrorPayload(redact.ScrubText(respBody))
			}
		}
	}
}

func clipErrorPayload(text string) string {
	runes := []rune(text)
	if len(runes) <= maxErrorPayloadLen {
		return text
	}
	return string(runes[:maxErrorPayloadLen]) + "…"
}

// sample keeps a uniform random subset of latencies (reservoir sampling, Algorithm R).
func (s *stats) sample(v float64) {
	if len(s.samples) < maxLatencySamples {
		s.samples = append(s.samples, v)
		return
	}
	if j := rand.IntN(s.total); j < maxLatencySamples {
		s.samples[j] = v
	}
}

// flushBucketLocked closes the active bucket and appends it to the bounded timeline.
// When the final window is very short (< 50 ms) and a prior bucket exists, leftover samples are
// folded into the last bucket so the chart never shows an artificial sub-millisecond RPS spike.
func (s *stats) flushBucketLocked(runStart, now time.Time, activeVUs int, done bool) {
	win := now.Sub(s.bucketStart)
	if win <= 0 {
		return
	}

	offsetMs := float64(now.Sub(runStart).Microseconds()) / 1000.0

	if done && len(s.timeline) > 0 && win < 50*time.Millisecond {
		last := &s.timeline[len(s.timeline)-1]
		prevStartMs := 0.0
		if len(s.timeline) > 1 {
			prevStartMs = s.timeline[len(s.timeline)-2].OffsetMs
		}
		totalReqs := last.Requests + s.bucketReqs
		if totalReqs > 0 {
			last.AvgMs = (last.AvgMs*float64(last.Requests) + s.bucketSumMs) / float64(totalReqs)
		}
		last.Requests = totalReqs
		last.Errors += s.bucketErrs
		last.Bytes += s.bucketBytes
		last.OffsetMs = offsetMs
		spanSec := math.Max((offsetMs-prevStartMs)/1000.0, 0.001)
		last.RPS = float64(last.Requests) / spanSec
		if s.bucketReqs > 0 {
			sorted := slices.Clone(s.bucketSamples)
			slices.Sort(sorted)
			last.P95Ms = max(last.P95Ms, percentile(sorted, 0.95))
		}

		s.resetBucketLocked(now)
		return
	}

	winSec := math.Max(win.Seconds(), 0.001)
	b := domain.LoadTestBucket{
		OffsetMs:  offsetMs,
		ActiveVUs: activeVUs,
		Requests:  s.bucketReqs,
		Errors:    s.bucketErrs,
		RPS:       float64(s.bucketReqs) / winSec,
		Bytes:     s.bucketBytes,
	}

	if s.bucketReqs > 0 {
		b.AvgMs = s.bucketSumMs / float64(s.bucketReqs)
		sorted := slices.Clone(s.bucketSamples)
		slices.Sort(sorted)
		b.P95Ms = percentile(sorted, 0.95)
	}

	s.timeline = append(s.timeline, b)
	if len(s.timeline) > maxTimelineBuckets {
		// Compact adjacent pairs evenly to keep memory and payload size strictly bounded.
		compacted := make([]domain.LoadTestBucket, 0, len(s.timeline)/2+1)
		prevEndMs := 0.0
		for i := 0; i < len(s.timeline); i += 2 {
			if i+1 >= len(s.timeline) {
				compacted = append(compacted, s.timeline[i])
				break
			}
			a, c := s.timeline[i], s.timeline[i+1]
			totalReqs := a.Requests + c.Requests
			avg := 0.0
			if totalReqs > 0 {
				avg = (a.AvgMs*float64(a.Requests) + c.AvgMs*float64(c.Requests)) / float64(totalReqs)
			}
			spanSec := math.Max((c.OffsetMs-prevEndMs)/1000.0, 0.001)
			compacted = append(compacted, domain.LoadTestBucket{
				OffsetMs:  c.OffsetMs,
				ActiveVUs: max(a.ActiveVUs, c.ActiveVUs),
				Requests:  totalReqs,
				Errors:    a.Errors + c.Errors,
				RPS:       float64(totalReqs) / spanSec,
				AvgMs:     avg,
				P95Ms:     max(a.P95Ms, c.P95Ms),
				Bytes:     a.Bytes + c.Bytes,
			})
			prevEndMs = c.OffsetMs
		}
		s.timeline = compacted
	}

	s.resetBucketLocked(now)
}

func (s *stats) resetBucketLocked(now time.Time) {
	s.bucketStart = now
	s.bucketReqs = 0
	s.bucketErrs = 0
	s.bucketSumMs = 0
	s.bucketBytes = 0
	s.bucketSamples = s.bucketSamples[:0]
}

func (s *stats) snapshot(
	runStart, now time.Time,
	activeVUs int,
	warmupActive bool,
	done bool,
	progressPct float64,
	thresholds *domain.LoadTestThresholds,
	flush bool,
) domain.LoadTestReport {
	s.mu.Lock()
	defer s.mu.Unlock()

	if flush {
		s.flushBucketLocked(runStart, now, activeVUs, done)
	}

	elapsedMs := math.Max(float64(now.Sub(runStart).Microseconds())/1000.0, 0.001)
	elapsedSec := elapsedMs / 1000.0

	statusCopy := make(map[string]int, len(s.statusCounts))
	for k, v := range s.statusCounts {
		statusCopy[k] = v
	}

	errCopy := make(map[string]int, len(s.errorCounts))
	for k, v := range s.errorCounts {
		errCopy[k] = v
	}

	payloadCopy := make(map[string]string, len(s.errorPayloads))
	for k, v := range s.errorPayloads {
		payloadCopy[k] = v
	}

	sampleCopy := slices.Clone(s.sampleErrors)
	timelineCopy := slices.Clone(s.timeline)

	report := domain.LoadTestReport{
		TotalRequests: s.total,
		SuccessCount:  s.success,
		ErrorCount:    s.failed,
		ElapsedMs:     elapsedMs,
		RPS:           float64(s.total) / elapsedSec,
		TotalBytes:    s.totalBytes,
		BytesPerSec:   float64(s.totalBytes) / elapsedSec,
		StatusCounts:  statusCopy,
		ErrorCounts:   errCopy,
		ErrorPayloads: payloadCopy,
		SampleErrors:  sampleCopy,
		Timeline:      timelineCopy,
		ActiveVUs:     activeVUs,
		WarmupActive:  warmupActive,
		Done:          done,
		ProgressPct:   math.Max(0, math.Min(100, progressPct)),
	}

	if s.total == 0 {
		report.Thresholds = evaluateThresholds(report, thresholds)
		return report
	}

	report.ErrorRatePct = float64(s.failed) / float64(s.total) * 100.0
	report.MinMs = s.minMs
	report.MaxMs = s.maxMs
	report.AvgMs = s.sumMs / float64(s.total)

	sorted := slices.Clone(s.samples)
	slices.Sort(sorted)

	report.P50Ms = percentile(sorted, 0.50)
	report.P90Ms = percentile(sorted, 0.90)
	report.P95Ms = percentile(sorted, 0.95)
	report.P99Ms = percentile(sorted, 0.99)
	report.P999Ms = percentile(sorted, 0.999)
	report.Histogram = buildHistogram(sorted)
	report.Thresholds = evaluateThresholds(report, thresholds)

	return report
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(math.Ceil(p*float64(len(sorted)))) - 1
	idx = max(0, min(idx, len(sorted)-1))
	return sorted[idx]
}

func buildHistogram(sorted []float64) []domain.LoadTestHistogramBucket {
	out := make([]domain.LoadTestHistogramBucket, len(histogramBounds))
	for i, b := range histogramBounds {
		out[i] = domain.LoadTestHistogramBucket{
			Label: b.label,
			MinMs: b.minMs,
			MaxMs: b.maxMs,
		}
	}

	for _, v := range sorted {
		for i, b := range histogramBounds {
			if v < b.maxMs || i == len(histogramBounds)-1 {
				out[i].Count++
				break
			}
		}
	}

	// Trim trailing empty buckets past the last populated range (keep at least 4 buckets).
	last := len(out) - 1
	for last > 3 && out[last].Count == 0 {
		last--
	}
	return out[:last+1]
}

func classifyError(err error, statusCode int) string {
	if err == nil {
		if statusCode >= 400 {
			return fmt.Sprintf("HTTP %d", statusCode)
		}
		return fmt.Sprintf("status %d", statusCode)
	}

	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return "timeout"
	}

	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "deadline exceeded") || strings.Contains(msg, "timeout"):
		return "timeout"
	case strings.Contains(msg, "no such host") || strings.Contains(msg, "lookup"):
		return "dns"
	case strings.Contains(msg, "tls") || strings.Contains(msg, "x509") || strings.Contains(msg, "certificate"):
		return "tls"
	case strings.Contains(msg, "connection refused") || strings.Contains(msg, "connection reset") || strings.Contains(msg, "eof"):
		return "connection"
	default:
		return "network"
	}
}

func evaluateThresholds(r domain.LoadTestReport, th *domain.LoadTestThresholds) []domain.LoadTestThresholdResult {
	if th == nil {
		return nil
	}

	var out []domain.LoadTestThresholdResult
	if th.MaxErrorRatePct != nil {
		out = append(out, domain.LoadTestThresholdResult{
			Metric: "Error rate",
			Target: fmt.Sprintf("≤ %.2f%%", *th.MaxErrorRatePct),
			Actual: fmt.Sprintf("%.2f%%", r.ErrorRatePct),
			Passed: r.ErrorRatePct <= *th.MaxErrorRatePct,
		})
	}
	if th.MaxP95Ms != nil {
		out = append(out, domain.LoadTestThresholdResult{
			Metric: "p95 latency",
			Target: fmt.Sprintf("≤ %.1f ms", *th.MaxP95Ms),
			Actual: fmt.Sprintf("%.1f ms", r.P95Ms),
			Passed: r.TotalRequests > 0 && r.P95Ms <= *th.MaxP95Ms,
		})
	}
	if th.MaxP99Ms != nil {
		out = append(out, domain.LoadTestThresholdResult{
			Metric: "p99 latency",
			Target: fmt.Sprintf("≤ %.1f ms", *th.MaxP99Ms),
			Actual: fmt.Sprintf("%.1f ms", r.P99Ms),
			Passed: r.TotalRequests > 0 && r.P99Ms <= *th.MaxP99Ms,
		})
	}
	if th.MinRPS != nil {
		out = append(out, domain.LoadTestThresholdResult{
			Metric: "Throughput",
			Target: fmt.Sprintf("≥ %.1f req/s", *th.MinRPS),
			Actual: fmt.Sprintf("%.1f req/s", r.RPS),
			Passed: r.RPS >= *th.MinRPS,
		})
	}

	return out
}
