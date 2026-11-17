package services

import "github.com/Amir-Zouerami/TAPA/internal/ports"

// WorkspaceDataService owns collections, folders, requests, examples, environments, secrets cache,
// history, settings, audit/session views, workspace snapshot, and database backup/probe.
type WorkspaceDataService struct{ *core }

// ExecutionService owns HTTP execution, cancellation, collection runs, load tests, template
// inspection, code generation, OAuth2 PKCE, GraphQL introspection, JSON filtering, and file saves.
type ExecutionService struct{ *core }

// ImportExportService owns all collection/spec import and export operations and import warnings.
type ImportExportService struct{ *core }

// SyncService owns BYOB sync and Schematica integration operations.
type SyncService struct{ *core }

// StreamService owns realtime streams (WebSocket, SSE, Socket.IO, MQTT), gRPC, local mock server,
// capture proxy, and the workspace cookie jar.
type StreamService struct{ *core }

// WorkspaceService owns workspace profile lifecycle (list, create, update, switch, delete).
type WorkspaceService struct{ *core }

// HostService owns OS launch arguments and deep-link parsing.
type HostService struct{ *core }

// Suite bundles the focused Wails services around one shared core so internal callers (CLI,
// command registry, IPC, MCP, tests) can call any capability method directly while Wails binds
// each focused service separately to the web view.
type Suite struct {
	*core
	*WorkspaceDataService
	*ExecutionService
	*ImportExportService
	*SyncService
	*StreamService
	*WorkspaceService
	*HostService
}

// NewSuite wires swappable ports into the focused application services and returns the Suite.
func NewSuite(
	workspace ports.WorkspaceStore,
	history ports.HistoryStore,
	settings ports.SettingsStore,
	secrets ports.SecretStore,
	executor ports.RequestExecutor,
	scripts ports.ScriptRunner,
	adapters Adapters,
) *Suite {
	c := newCore(workspace, history, settings, secrets, executor, scripts, adapters)
	return &Suite{
		core:                 c,
		WorkspaceDataService: &WorkspaceDataService{core: c},
		ExecutionService:     &ExecutionService{core: c},
		ImportExportService:  &ImportExportService{core: c},
		SyncService:          &SyncService{core: c},
		StreamService:        &StreamService{core: c},
		WorkspaceService:     &WorkspaceService{core: c},
		HostService:          &HostService{core: c},
	}
}
