package events

import (
	"sync"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

var _ ports.EventBus = (*Bus)(nil)

// Bus is a thread-safe, non-blocking fan-out event bus for state-change notifications.
type Bus struct {
	mu     sync.RWMutex
	nextID uint64
	subs   map[uint64]chan domain.ChangeEvent
}

// NewBus returns an empty event bus ready for concurrent publish and subscribe calls.
func NewBus() *Bus {
	return &Bus{subs: make(map[uint64]chan domain.ChangeEvent)}
}

// Emit delivers ev to every subscriber without blocking; slow subscribers drop overflow events
// rather than stalling service writes.
func (b *Bus) Emit(ev domain.ChangeEvent) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	for _, ch := range b.subs {
		select {
		case ch <- ev:
		default:
		}
	}
}

// Subscribe returns a buffered channel receiving future events and a cancel function to unsubscribe.
func (b *Bus) Subscribe() (<-chan domain.ChangeEvent, func()) {
	ch := make(chan domain.ChangeEvent, 64)

	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.subs[id] = ch
	b.mu.Unlock()

	var once sync.Once
	cancel := func() {
		once.Do(func() {
			b.mu.Lock()
			if existing, ok := b.subs[id]; ok {
				delete(b.subs, id)
				close(existing)
			}
			b.mu.Unlock()
		})
	}

	return ch, cancel
}
