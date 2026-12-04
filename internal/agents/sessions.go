package agents

import (
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

type trackedSession struct {
	info   domain.AgentSession
	cancel func()
}

// SessionTracker maintains the live list of connected MCP/IPC agent sessions and notifies the
// event bus whenever clients connect, disconnect, or are terminated by the kill switch.
type SessionTracker struct {
	mu       sync.Mutex
	sessions map[string]*trackedSession
	bus      ports.EventBus
}

// NewSessionTracker creates an empty tracker; bus may be nil.
func NewSessionTracker(bus ports.EventBus) *SessionTracker {
	return &SessionTracker{
		sessions: make(map[string]*trackedSession),
		bus:      bus,
	}
}

// Register adds a connected client session and returns its generated ID.
func (t *SessionTracker) Register(clientName, transport string, cancel func()) string {
	if strings.TrimSpace(clientName) == "" {
		clientName = "mcp-client"
	}

	if strings.TrimSpace(transport) == "" {
		transport = "ipc"
	}

	id := domain.NewID("ses-")
	now := time.Now().UTC().Format(time.RFC3339Nano)

	t.mu.Lock()
	t.sessions[id] = &trackedSession{
		info: domain.AgentSession{
			ID:          id,
			ClientName:  clientName,
			Transport:   transport,
			ConnectedAt: now,
			LastCallAt:  now,
		},
		cancel: cancel,
	}
	t.mu.Unlock()

	t.emit("connected", id)

	return id
}

// Touch updates the last-call timestamp and increments the call counter for id.
func (t *SessionTracker) Touch(id string) {
	t.mu.Lock()
	if s, ok := t.sessions[id]; ok {
		s.info.LastCallAt = time.Now().UTC().Format(time.RFC3339Nano)
		s.info.Calls++
	}
	t.mu.Unlock()

	t.emit("call", id)
}

// Unregister removes a session once it disconnects.
func (t *SessionTracker) Unregister(id string) {
	t.mu.Lock()
	_, existed := t.sessions[id]
	delete(t.sessions, id)
	t.mu.Unlock()

	if existed {
		t.emit("disconnected", id)
	}
}

// List returns a snapshot of currently connected sessions ordered oldest first.
func (t *SessionTracker) List() []domain.AgentSession {
	t.mu.Lock()
	out := make([]domain.AgentSession, 0, len(t.sessions))
	for _, s := range t.sessions {
		out = append(out, s.info)
	}
	t.mu.Unlock()

	sort.Slice(out, func(i, j int) bool {
		return out[i].ConnectedAt < out[j].ConnectedAt
	})

	return out
}

// DisconnectAll removes every active session and invokes its cancel callback.
func (t *SessionTracker) DisconnectAll() int {
	t.mu.Lock()
	cancels := make([]func(), 0, len(t.sessions))
	for id, s := range t.sessions {
		if s.cancel != nil {
			cancels = append(cancels, s.cancel)
		}
		delete(t.sessions, id)
	}
	t.mu.Unlock()

	for _, fn := range cancels {
		fn()
	}

	if len(cancels) > 0 {
		t.emit("disconnected_all", "")
	}

	return len(cancels)
}

func (t *SessionTracker) emit(action, id string) {
	if t.bus == nil {
		return
	}

	t.bus.Emit(domain.ChangeEvent{
		Topic:    domain.TopicAgents,
		EntityID: id,
		Action:   action,
		Source:   "agent",
	})
}
