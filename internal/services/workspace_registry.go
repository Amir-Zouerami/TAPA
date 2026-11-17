package services

import (
	"context"
	"fmt"
	"sync"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

type workspaceIDContextKey struct{}

// WithWorkspaceID returns a context that directs service calls to the given workspace ID.
// An empty ID leaves the default (last-opened) workspace selection unchanged.
func WithWorkspaceID(ctx context.Context, workspaceID string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if workspaceID == "" {
		return ctx
	}

	return context.WithValue(ctx, workspaceIDContextKey{}, workspaceID)
}

// WorkspaceIDFromContext returns the explicit workspace ID carried by ctx, or "".
func WorkspaceIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if id, ok := ctx.Value(workspaceIDContextKey{}).(string); ok {
		return id
	}

	return ""
}

// servicePorts is a consistent set of ports bound to a single workspace.
type servicePorts struct {
	workspaceID string
	workspace   ports.WorkspaceStore
	history     ports.HistoryStore
	settings    ports.SettingsStore
	secrets     ports.SecretStore
	vault       *secretVault
}

type workspaceEntry struct {
	id    string
	ports servicePorts
	close func() error
}

// workspaceRegistry keeps open workspaces keyed by ID so concurrent calls against
// different workspaces never swap a shared active store or race on database handles.
type workspaceRegistry struct {
	mu        sync.RWMutex
	defaultID string
	host      WorkspaceHost
	entries   map[string]*workspaceEntry
}

func newWorkspaceRegistry(defaultID string, initial WorkspaceBundle) *workspaceRegistry {
	if defaultID == "" {
		defaultID = domain.DefaultWorkspaceID
	}

	entry := &workspaceEntry{
		id: defaultID,
		ports: servicePorts{
			workspaceID: defaultID,
			workspace:   initial.Workspace,
			history:     initial.History,
			settings:    initial.Settings,
			secrets:     initial.Secrets,
			vault:       newSecretVault(initial.Secrets),
		},
		close: initial.Close,
	}

	return &workspaceRegistry{
		defaultID: defaultID,
		entries: map[string]*workspaceEntry{
			defaultID: entry,
		},
	}
}

func (r *workspaceRegistry) setHost(host WorkspaceHost, activeID string, closeCurrent func() error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.host = host
	if activeID != "" && activeID != r.defaultID {
		if entry, ok := r.entries[r.defaultID]; ok && len(r.entries) == 1 {
			delete(r.entries, r.defaultID)
			entry.id = activeID
			entry.ports.workspaceID = activeID
			r.entries[activeID] = entry
		}
		r.defaultID = activeID
	}
	if entry, ok := r.entries[r.defaultID]; ok && closeCurrent != nil {
		entry.close = closeCurrent
	}
}

func (r *workspaceRegistry) getHost() WorkspaceHost {
	r.mu.RLock()
	h := r.host
	r.mu.RUnlock()

	return h
}

func (r *workspaceRegistry) setDefaultID(id string) {
	r.mu.Lock()
	r.defaultID = id
	r.mu.Unlock()
}

// resolve returns the ports for ctx's explicit workspace ID, or the last-opened workspace
// when ctx carries none. It falls back to the default entry if no multi-workspace host is attached.
func (r *workspaceRegistry) resolve(ctx context.Context) (servicePorts, error) {
	id := WorkspaceIDFromContext(ctx)

	r.mu.RLock()
	if id == "" {
		id = r.defaultID
	}
	entry, ok := r.entries[id]
	host := r.host
	r.mu.RUnlock()

	if ok {
		return entry.ports, nil
	}
	if host == nil {
		return servicePorts{}, fmt.Errorf("workspace %q not found", id)
	}

	entry, err := r.open(ctx, id)
	if err != nil {
		return servicePorts{}, err
	}

	return entry.ports, nil
}

// open returns an already-open entry for id, or opens it through the host and caches it.
func (r *workspaceRegistry) open(ctx context.Context, id string) (*workspaceEntry, error) {
	r.mu.RLock()
	if entry, ok := r.entries[id]; ok {
		r.mu.RUnlock()
		return entry, nil
	}
	r.mu.RUnlock()

	r.mu.Lock()
	defer r.mu.Unlock()

	if entry, ok := r.entries[id]; ok {
		return entry, nil
	}
	if r.host == nil {
		return nil, fmt.Errorf("workspace %q not found", id)
	}

	state, err := r.host.Load()
	if err != nil {
		return nil, fmt.Errorf("load workspace registry: %w", err)
	}
	found := false
	for _, p := range state.Profiles {
		if p.ID == id {
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("workspace %q not found", id)
	}

	bundle, err := r.host.Open(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("open workspace %q: %w", id, err)
	}

	entry := &workspaceEntry{
		id: id,
		ports: servicePorts{
			workspaceID: id,
			workspace:   bundle.Workspace,
			history:     bundle.History,
			settings:    bundle.Settings,
			secrets:     bundle.Secrets,
			vault:       newSecretVault(bundle.Secrets),
		},
		close: bundle.Close,
	}
	r.entries[id] = entry

	return entry, nil
}

// detach removes an open entry from the registry so it can be purged and closed.
func (r *workspaceRegistry) detach(id string) *workspaceEntry {
	r.mu.Lock()
	defer r.mu.Unlock()

	entry, ok := r.entries[id]
	if !ok {
		return nil
	}
	delete(r.entries, id)

	return entry
}

// closeAll closes every open workspace handle registered in r.
func (r *workspaceRegistry) closeAll() {
	r.mu.Lock()
	entries := make([]*workspaceEntry, 0, len(r.entries))
	for id, entry := range r.entries {
		entries = append(entries, entry)
		delete(r.entries, id)
	}
	r.mu.Unlock()

	for _, entry := range entries {
		if entry.close != nil {
			_ = entry.close()
		}
	}
}
