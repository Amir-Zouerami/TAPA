package httpx

import (
	"context"
	"crypto/tls"
	"net/http/httptrace"
	"strconv"
	"sync"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// timingTracer records connection-phase timestamps and the header fields actually written to the
// wire. Happy Eyeballs races IPv4/IPv6 dials concurrently, so every write is mutex-guarded.
type timingTracer struct {
	mu sync.Mutex

	dnsStart, dnsDone         time.Time
	connectStart, connectDone time.Time
	tlsStart, tlsDone         time.Time
	wroteReq, firstByte       time.Time

	wireHeaders []domain.KeyValue

	// gotConn / freshConn record whether any connection was obtained and whether any had to be
	// dialled, so the waterfall can say "connection reused" instead of showing silent zeros.
	gotConn, freshConn bool
}

func (t *timingTracer) set(dst *time.Time) {
	t.mu.Lock()
	*dst = time.Now()
	t.mu.Unlock()
}

// clientTrace returns the httptrace hooks that feed this tracer.
func (t *timingTracer) clientTrace() *httptrace.ClientTrace {
	return &httptrace.ClientTrace{
		// A new attempt (first request, redirect hop, digest retry) starts a fresh header capture.
		GetConn: func(string) {
			t.mu.Lock()
			t.wireHeaders = nil
			t.mu.Unlock()
		},
		GotConn: func(info httptrace.GotConnInfo) {
			t.mu.Lock()
			t.gotConn = true
			t.freshConn = t.freshConn || !info.Reused
			t.mu.Unlock()
		},
		DNSStart: func(httptrace.DNSStartInfo) { t.set(&t.dnsStart) },
		DNSDone:  func(httptrace.DNSDoneInfo) { t.set(&t.dnsDone) },
		ConnectStart: func(_, _ string) {
			t.mu.Lock()
			if t.connectStart.IsZero() {
				t.connectStart = time.Now()
			}

			t.mu.Unlock()
		},
		ConnectDone: func(_, _ string, err error) {
			t.mu.Lock()
			if t.connectDone.IsZero() || err == nil {
				t.connectDone = time.Now()
			}

			t.mu.Unlock()
		},
		TLSHandshakeStart:    func() { t.set(&t.tlsStart) },
		TLSHandshakeDone:     func(tls.ConnectionState, error) { t.set(&t.tlsDone) },
		WroteRequest:         func(httptrace.WroteRequestInfo) { t.set(&t.wroteReq) },
		GotFirstResponseByte: func() { t.set(&t.firstByte) },
		WroteHeaderField: func(key string, value []string) {
			t.mu.Lock()
			for _, v := range value {
				t.wireHeaders = append(t.wireHeaders, domain.KeyValue{Key: key, Value: v, Enabled: true})
			}

			t.mu.Unlock()
		},
	}
}

// waterfall computes the phase timings for an execution that ended at overallEnd.
func (t *timingTracer) waterfall(overallStart, overallEnd time.Time) domain.TimingWaterfall {
	t.mu.Lock()
	defer t.mu.Unlock()

	timing := computeWaterfall(overallStart, overallEnd,
		t.dnsStart, t.dnsDone, t.connectStart, t.connectDone, t.tlsStart, t.tlsDone, t.wroteReq, t.firstByte)
	timing.ConnectionReused = t.gotConn && !t.freshConn

	return timing
}

// capturedWireHeaders returns the header fields written for the last request attempt.
func (t *timingTracer) capturedWireHeaders() []domain.KeyValue {
	t.mu.Lock()
	defer t.mu.Unlock()

	out := make([]domain.KeyValue, len(t.wireHeaders))
	copy(out, t.wireHeaders)
	for i := range out {
		out[i].ID = "wire-" + strconv.Itoa(i)
	}

	return out
}

func computeWaterfall(
	overallStart, overallEnd,
	dnsStart, dnsDone,
	connectStart, connectDone,
	tlsStart, tlsDone,
	wroteReq, firstByte time.Time,
) domain.TimingWaterfall {
	ms := func(a, b time.Time) float64 {
		if a.IsZero() || b.IsZero() || b.Before(a) {
			return 0
		}

		return float64(b.Sub(a).Microseconds()) / 1000.0
	}

	ttfbAnchor := wroteReq
	if ttfbAnchor.IsZero() {
		ttfbAnchor = overallStart
	}

	downloadAnchor := firstByte
	if downloadAnchor.IsZero() {
		downloadAnchor = overallStart
	}

	return domain.TimingWaterfall{
		DNSLookupMs:    ms(dnsStart, dnsDone),
		TCPConnectMs:   ms(connectStart, connectDone),
		TLSHandshakeMs: ms(tlsStart, tlsDone),
		TTFBMs:         ms(ttfbAnchor, firstByte),
		DownloadMs:     ms(downloadAnchor, overallEnd),
		TotalMs:        ms(overallStart, overallEnd),
	}
}

func contextWithTrace(ctx context.Context, t *timingTracer) context.Context {
	return httptrace.WithClientTrace(ctx, t.clientTrace())
}
