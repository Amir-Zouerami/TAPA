package loadtest

import (
	"context"
	"fmt"
	"math/rand/v2"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

const (
	maxVirtualUsers  = 200
	maxDurationSec   = 300
	maxIterations    = 50000
	maxRampUpSec     = 120
	maxWarmupSec     = 60
	maxThinkTimeMs   = 30000
	maxRPSCap        = 100000.0
	progressInterval = 250 * time.Millisecond

	defaultVirtualUsers = 5
	defaultDuration     = 5 * time.Second
)

// ProgressFunc receives live telemetry snapshots during a load test run.
type ProgressFunc func(domain.LoadTestReport)

// Run executes a bounded concurrent load test without progress callbacks.
func Run(
	ctx context.Context,
	exec ports.RequestExecutor,
	req domain.Request,
	scopes domain.VariableScope,
	cfg domain.LoadTestConfig,
) (domain.LoadTestReport, error) {
	return RunWithProgress(ctx, exec, req, scopes, cfg, nil)
}

// RunWithProgress executes a bounded concurrent load test with optional ramp-up, warmup,
// think-time jitter, shared RPS cap, SLA thresholds, and periodic live telemetry snapshots.
func RunWithProgress(
	ctx context.Context,
	exec ports.RequestExecutor,
	req domain.Request,
	scopes domain.VariableScope,
	cfg domain.LoadTestConfig,
	onProgress ProgressFunc,
) (domain.LoadTestReport, error) {
	if exec == nil {
		return domain.LoadTestReport{}, fmt.Errorf("request executor is nil")
	}

	r := newLoadRun(exec, req, scopes, cfg)
	var cancel context.CancelFunc
	r.ctx, cancel = r.runContext(ctx)
	defer cancel()

	if timer := r.startWarmupTimer(); timer != nil {
		defer timer.Stop()
	}

	stopProgress := make(chan struct{})
	var progressWG sync.WaitGroup
	if onProgress != nil {
		progressWG.Add(1)
		go func() {
			defer progressWG.Done()
			r.streamProgress(stopProgress, onProgress)
		}()
	}

	var wg sync.WaitGroup
	wg.Add(r.vus)
	for i := range r.vus {
		go func(delay time.Duration) {
			defer wg.Done()
			r.virtualUser(delay)
		}(r.startDelay(i))
	}
	wg.Wait()
	close(stopProgress)
	progressWG.Wait()

	mStart, warming := r.measureWindow()
	final := r.stats.snapshot(mStart, time.Now(), 0, warming, true, 100, cfg.Thresholds, true)
	if onProgress != nil {
		onProgress(final)
	}
	return final, nil
}

// loadRun holds the shared state of one load test run.
type loadRun struct {
	ctx         context.Context
	exec        ports.RequestExecutor
	req         domain.Request
	scopes      domain.VariableScope
	cfg         domain.LoadTestConfig
	vus         int
	iterations  int
	rampUp      time.Duration
	warmup      time.Duration
	thinkBase   time.Duration
	thinkJitter int
	totalDur    time.Duration
	pacer       *rpsPacer
	stats       *stats
	runStart    time.Time

	remaining  atomic.Int64
	activeVUs  atomic.Int64
	completed  atomic.Int64
	warmupDone atomic.Bool

	measureMu    sync.Mutex
	measureStart time.Time
}

func newLoadRun(
	exec ports.RequestExecutor,
	req domain.Request,
	scopes domain.VariableScope,
	cfg domain.LoadTestConfig,
) *loadRun {
	r := &loadRun{
		exec:        exec,
		req:         req,
		scopes:      scopes,
		cfg:         cfg,
		vus:         clampVirtualUsers(cfg.VirtualUsers),
		iterations:  max(0, min(cfg.Iterations, maxIterations)),
		rampUp:      clampSeconds(cfg.RampUpSec, maxRampUpSec),
		warmup:      clampSeconds(cfg.WarmupSec, maxWarmupSec),
		thinkBase:   time.Duration(max(0, min(cfg.ThinkTimeMs, maxThinkTimeMs))) * time.Millisecond,
		thinkJitter: max(0, min(cfg.ThinkTimeJitterMs, maxThinkTimeMs)),
		runStart:    time.Now(),
	}
	r.measureStart = r.runStart
	r.stats = newStats(r.runStart)
	if cfg.MaxRPS > 0 {
		r.pacer = newRPSPacer(min(cfg.MaxRPS, maxRPSCap))
	}
	if r.iterations > 0 {
		r.remaining.Store(int64(r.iterations))
	}
	if r.warmup <= 0 {
		r.warmupDone.Store(true)
	}
	return r
}

// runContext bounds the run by duration when no iteration count is set.
func (r *loadRun) runContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if r.iterations > 0 {
		return context.WithCancel(ctx)
	}
	r.totalDur = runDuration(r.cfg.DurationSec) + r.warmup
	return context.WithTimeout(ctx, r.totalDur)
}

// startWarmupTimer resets the statistics once the warmup window ends.
func (r *loadRun) startWarmupTimer() *time.Timer {
	if r.warmup <= 0 {
		return nil
	}
	return time.AfterFunc(r.warmup, func() {
		if r.ctx.Err() != nil {
			return
		}
		now := time.Now()
		r.measureMu.Lock()
		r.measureStart = now
		r.stats.reset(now)
		r.warmupDone.Store(true)
		r.measureMu.Unlock()
	})
}

func (r *loadRun) measureWindow() (time.Time, bool) {
	r.measureMu.Lock()
	defer r.measureMu.Unlock()
	return r.measureStart, !r.warmupDone.Load()
}

func (r *loadRun) progressPct(now time.Time) float64 {
	if r.iterations > 0 {
		return float64(r.completed.Load()) / float64(r.iterations) * 100.0
	}
	if r.totalDur <= 0 {
		return 0
	}
	return float64(now.Sub(r.runStart)) / float64(r.totalDur) * 100.0
}

// streamProgress emits live snapshots on a fixed interval without blocking virtual users.
func (r *loadRun) streamProgress(stop <-chan struct{}, onProgress ProgressFunc) {
	ticker := time.NewTicker(progressInterval)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case now := <-ticker.C:
			mStart, warming := r.measureWindow()
			onProgress(r.stats.snapshot(
				mStart, now, int(r.activeVUs.Load()), warming, false,
				r.progressPct(now), r.cfg.Thresholds, true,
			))
		}
	}
}

func (r *loadRun) startDelay(i int) time.Duration {
	if r.rampUp <= 0 || r.vus <= 1 {
		return 0
	}
	return time.Duration(int64(r.rampUp) * int64(i) / int64(r.vus-1))
}

// virtualUser runs one simulated user until the run ends.
func (r *loadRun) virtualUser(delay time.Duration) {
	if delay > 0 && !sleepContext(r.ctx, delay) {
		return
	}
	r.activeVUs.Add(1)
	defer r.activeVUs.Add(-1)

	for r.ctx.Err() == nil {
		if r.iterations > 0 && r.warmupDone.Load() && r.remaining.Add(-1) < 0 {
			return
		}
		if r.pacer != nil && !r.pacer.wait(r.ctx) {
			return
		}
		if !r.iterate() {
			return
		}
		if !r.think() {
			return
		}
	}
}

// iterate sends one request and records it. It reports false when the run window closed.
func (r *loadRun) iterate() bool {
	t0 := time.Now()
	res, err := r.exec.Execute(r.ctx, r.req, r.scopes)
	elapsedMs := float64(time.Since(t0).Microseconds()) / 1000.0

	// Requests aborted because the run window closed or the user cancelled are not
	// real failures; counting them would skew latency and error-rate statistics.
	if err != nil && r.ctx.Err() != nil {
		return false
	}

	respBytes := res.SizeBytes
	if respBytes <= 0 && len(res.Body) > 0 {
		respBytes = int64(len(res.Body))
	}
	r.stats.record(elapsedMs, res.StatusCode, respBytes, res.Body, err)
	if r.warmupDone.Load() {
		r.completed.Add(1)
	}
	return true
}

// think waits the configured think time. It reports false when the run window closed.
func (r *loadRun) think() bool {
	if r.thinkBase <= 0 && r.thinkJitter <= 0 {
		return true
	}
	wait := r.thinkBase
	if r.thinkJitter > 0 {
		wait += time.Duration(rand.IntN(r.thinkJitter+1)) * time.Millisecond
	}
	return wait <= 0 || sleepContext(r.ctx, wait)
}

func clampVirtualUsers(requested int) int {
	switch {
	case requested <= 0:
		return defaultVirtualUsers
	case requested > maxVirtualUsers:
		return maxVirtualUsers
	default:
		return requested
	}
}

func clampSeconds(requested, maxSec int) time.Duration {
	switch {
	case requested <= 0:
		return 0
	case requested > maxSec:
		return time.Duration(maxSec) * time.Second
	default:
		return time.Duration(requested) * time.Second
	}
}

func runDuration(seconds int) time.Duration {
	switch {
	case seconds <= 0:
		return defaultDuration
	case seconds > maxDurationSec:
		return maxDurationSec * time.Second
	default:
		return time.Duration(seconds) * time.Second
	}
}

func sleepContext(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

// rpsPacer spaces request starts across concurrent virtual users to stay near a target RPS cap.
type rpsPacer struct {
	mu       sync.Mutex
	interval time.Duration
	next     time.Time
}

func newRPSPacer(rps float64) *rpsPacer {
	iv := time.Duration(float64(time.Second) / rps)
	if iv < time.Microsecond {
		iv = time.Microsecond
	}
	return &rpsPacer{interval: iv}
}

func (p *rpsPacer) wait(ctx context.Context) bool {
	p.mu.Lock()
	now := time.Now()
	if p.next.Before(now) {
		p.next = now
	}
	slot := p.next
	p.next = slot.Add(p.interval)
	p.mu.Unlock()

	if wait := time.Until(slot); wait > 0 {
		return sleepContext(ctx, wait)
	}
	return ctx.Err() == nil
}
