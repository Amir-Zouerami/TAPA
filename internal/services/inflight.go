package services

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
)

// cancelTombstoneTTL bounds how long a cancel request for a not-yet-registered run is remembered.
const cancelTombstoneTTL = 5 * time.Second

// inflightRegistry tracks cancellable runs (requests, load tests, collection runs) by caller-visible ID.
type inflightRegistry struct {
	mu      sync.Mutex
	seq     uint64
	entries map[string]inflightEntry
	// cancelled remembers cancel requests that arrived before the run registered itself.
	cancelled map[string]time.Time
}

type inflightEntry struct {
	seq    uint64
	cancel context.CancelFunc
}

func newInflightRegistry() *inflightRegistry {
	return &inflightRegistry{
		entries:   make(map[string]inflightEntry),
		cancelled: make(map[string]time.Time),
	}
}

// begin registers a run under id (generated when empty) and returns its cancellable context, the
// effective id, and a release function that must always be called. Re-using the id of a live run
// cancels that earlier run, matching "send again" semantics.
func (r *inflightRegistry) begin(parent context.Context, id string) (context.Context, string, func()) {
	if id == "" {
		id = uuid.NewString()
	}

	ctx, cancel := context.WithCancel(parent)

	r.mu.Lock()
	r.seq++
	seq := r.seq
	if prev, exists := r.entries[id]; exists {
		prev.cancel()
	}

	r.entries[id] = inflightEntry{seq: seq, cancel: cancel}
	r.sweepTombstonesLocked()
	if _, wasCancelled := r.cancelled[id]; wasCancelled {
		delete(r.cancelled, id)
		cancel()
	}

	r.mu.Unlock()

	release := func() {
		cancel()

		r.mu.Lock()
		if cur, exists := r.entries[id]; exists && cur.seq == seq {
			delete(r.entries, id)
		}

		r.mu.Unlock()
	}

	return ctx, id, release
}

// cancel aborts the run registered under id. A cancel that beats registration is remembered briefly
// so the run is aborted the moment it starts; it still reports false because nothing was running.
func (r *inflightRegistry) cancel(id string) bool {
	r.mu.Lock()
	entry, ok := r.entries[id]
	if !ok && id != "" {
		r.cancelled[id] = time.Now()
	}

	r.mu.Unlock()

	if ok {
		entry.cancel()
	}

	return ok
}

// cancelAll aborts every live run (used on shutdown).
func (r *inflightRegistry) cancelAll() {
	r.mu.Lock()
	entries := make([]inflightEntry, 0, len(r.entries))
	for _, entry := range r.entries {
		entries = append(entries, entry)
	}

	r.mu.Unlock()

	for _, entry := range entries {
		entry.cancel()
	}
}

func (r *inflightRegistry) sweepTombstonesLocked() {
	cutoff := time.Now().Add(-cancelTombstoneTTL)
	for id, at := range r.cancelled {
		if at.Before(cutoff) {
			delete(r.cancelled, id)
		}
	}
}
