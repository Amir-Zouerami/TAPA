package services

import (
	"context"
	"sync"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

// core holds the shared dependencies, registries, and unexported helpers embedded by each
// focused Wails service. Keeping all state and cross-service helpers unexported ensures each
// Wails service exposes only the methods belonging to its own capability.
type core struct {
	executor    ports.RequestExecutor
	scripts     ports.ScriptRunner
	schematica  ports.SchematicaClient
	byob        ports.BYOBSync
	realtime    ports.Realtime
	mockSrv     ports.MockServer
	grpc        ports.GRPCClient
	proxy       ports.CaptureProxy
	extSecrets  ports.ExternalSecrets
	interchange ports.Interchange
	tools       ports.HTTPTools
	storage     ports.StorageProbe

	// files shows the native save dialog; nil when the host provides none (CLI, MCP, tests).
	files ports.FileSaver

	// updates reads the newest release; opener shows its page in the browser (nil outside the desktop shell).
	updates ports.UpdateChecker
	opener  ports.URLOpener

	// picker shows the native "Open" dialog and folders opens a folder in the file manager; both nil outside the desktop shell.
	picker  ports.FilePicker
	folders ports.FolderOpener

	// latestRelease is the page of the newest release seen, the only address OpenReleasePage may open.
	releaseMu     sync.Mutex
	latestRelease string

	// workspaces owns open workspace stores keyed by ID, resolved per call from ctx.
	workspaces *workspaceRegistry

	// inflight tracks cancellable executions (requests, load tests, collection runs) by caller ID.
	inflight *inflightRegistry

	// writeMu serialises workspace mutations that touch keychain-backed secrets so overlapping
	// writes of one entity cannot schedule deletion of a keychain entry the other just referenced.
	writeMu sync.Mutex

	pendingLaunchMu   sync.Mutex
	pendingLaunchArgs []string
	// launchArchives holds .tapa paths that arrived as launch arguments; only these may be imported by path.
	launchArchives map[string]bool

	// lastImportWarnings describes what the last import/sync sanitised (stripped file paths, secret refs).
	warnMu             sync.Mutex
	lastImportWarnings []string

	// bus emits domain change events so the desktop UI refreshes slices live.
	bus ports.EventBus

	// loadTestSink streams live load-test telemetry snapshots to the desktop shell.
	loadTestSink func(ev domain.LoadTestProgressEvent)

	// sessions tracks live IPC/MCP clients for Settings > Agents (MCP) and kill-switch disconnects.
	sessions   ports.SessionLister
	httpStatus ports.AgentHTTPStatusProvider
}

func newCore(
	workspace ports.WorkspaceStore,
	history ports.HistoryStore,
	settings ports.SettingsStore,
	secrets ports.SecretStore,
	executor ports.RequestExecutor,
	scripts ports.ScriptRunner,
	adapters Adapters,
) *core {
	return &core{
		workspaces: newWorkspaceRegistry(domain.DefaultWorkspaceID, WorkspaceBundle{
			Workspace: workspace,
			History:   history,
			Settings:  settings,
			Secrets:   secrets,
		}),
		executor:    executor,
		scripts:     scripts,
		schematica:  adapters.Schematica,
		byob:        adapters.BYOB,
		realtime:    adapters.Realtime,
		mockSrv:     adapters.MockServer,
		grpc:        adapters.GRPC,
		proxy:       adapters.Capture,
		extSecrets:  adapters.Secrets,
		interchange: adapters.Interchange,
		tools:       adapters.Tools,
		storage:     adapters.Storage,
		updates:     adapters.Updates,
		inflight:    newInflightRegistry(),
	}
}

// portsFor resolves the workspace ports for ctx's explicit workspace ID, falling back to
// the default (last-opened) workspace when ctx carries none.
func (s *core) portsFor(ctx context.Context) (servicePorts, error) {
	return s.workspaces.resolve(ctx)
}

// currentPorts returns a consistent snapshot of the workspace ports for the default workspace.
// Prefer portsFor(ctx) so explicit workspaceId calls route to the requested workspace.
func (s *core) currentPorts() servicePorts {
	p, _ := s.workspaces.resolve(context.Background())
	return p
}

func (s *core) ws(ctx ...context.Context) ports.WorkspaceStore {
	var c context.Context
	if len(ctx) > 0 {
		c = ctx[0]
	}
	p, _ := s.workspaces.resolve(c)
	return p.workspace
}

func (s *core) hist(ctx ...context.Context) ports.HistoryStore {
	var c context.Context
	if len(ctx) > 0 {
		c = ctx[0]
	}
	p, _ := s.workspaces.resolve(c)
	return p.history
}

func (s *core) cfg(ctx ...context.Context) ports.SettingsStore {
	var c context.Context
	if len(ctx) > 0 {
		c = ctx[0]
	}
	p, _ := s.workspaces.resolve(c)
	return p.settings
}

func (s *core) sec(ctx ...context.Context) ports.SecretStore {
	var c context.Context
	if len(ctx) > 0 {
		c = ctx[0]
	}
	p, _ := s.workspaces.resolve(c)
	return p.secrets
}

func (s *core) vlt(ctx ...context.Context) *secretVault {
	var c context.Context
	if len(ctx) > 0 {
		c = ctx[0]
	}
	p, _ := s.workspaces.resolve(c)
	return p.vault
}

// registerLaunchArchive remembers a .tapa path that arrived as a launch argument.
func (s *core) registerLaunchArchive(path string) {
	s.pendingLaunchMu.Lock()
	defer s.pendingLaunchMu.Unlock()

	if s.launchArchives == nil {
		s.launchArchives = make(map[string]bool)
	}

	s.launchArchives[path] = true
}

// takeLaunchArchive consumes the one-shot permission to import path; it reports false for any
// path that was not provided as a launch argument (or was already imported).
func (s *core) takeLaunchArchive(path string) bool {
	s.pendingLaunchMu.Lock()
	defer s.pendingLaunchMu.Unlock()

	allowed := s.launchArchives[path]
	delete(s.launchArchives, path)

	return allowed
}

// setFileSaver installs the native "Save as" dialog used by SaveResponseToFile and SaveTextFile.
func (s *core) setFileSaver(saver ports.FileSaver) {
	s.files = saver
}

// setPendingLaunchArgs records OS command-line arguments (tapa:// URIs or .tapa file paths)
// passed when launching the desktop application so the UI can handle them once initialized.
func (s *core) setPendingLaunchArgs(args []string) {
	s.pendingLaunchMu.Lock()
	s.pendingLaunchArgs = append([]string(nil), args...)
	s.pendingLaunchMu.Unlock()
}

// shutdown releases active realtime sockets, mock HTTP server, and capture proxy listeners on app exit.
func (s *core) shutdown(ctx context.Context) {
	s.inflight.cancelAll()

	if closer, ok := s.executor.(interface{ Close() }); ok {
		closer.Close()
	}

	if s.realtime != nil {
		s.realtime.CloseAll()
	}

	if s.mockSrv != nil {
		_ = s.mockSrv.Stop(ctx)
	}

	if s.proxy != nil {
		_ = s.proxy.Stop(ctx)
	}

	s.writeMu.Lock()
	s.workspaces.closeAll()
	s.writeMu.Unlock()
}

// cookieStore returns the executor's cookie jar, or nil when the executor keeps none.
func (s *core) cookieStore() ports.CookieStore {
	if owner, ok := s.executor.(ports.CookieOwner); ok {
		return owner.CookieStore()
	}

	return nil
}

func mergePulledCollection(local []domain.Collection, remote domain.Collection) domain.Collection {
	for _, l := range local {
		if l.ID == remote.ID {
			remote.SharedAuth = mergeAuthSecrets(l.SharedAuth, remote.SharedAuth)
			remote.SharedHeaders = mergeRedactedKV(l.SharedHeaders, remote.SharedHeaders)
			remote.Variables = mergeRedactedVars(l.Variables, remote.Variables)
			return remote
		}
	}

	return remote
}

func mergePulledEnvironment(local []domain.Environment, remote domain.Environment) domain.Environment {
	for _, l := range local {
		if l.ID == remote.ID {
			remote.Variables = mergeRedactedVars(l.Variables, remote.Variables)
			return remote
		}
	}

	return remote
}
