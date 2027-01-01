package ports

import (
	"context"
	"errors"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// WorkspaceStore defines swappable persistence for collections, folders, requests,
// examples, and environments (implemented by SQLite by default and PostgreSQL optionally).
type WorkspaceStore interface {
	ListCollections(ctx context.Context) ([]domain.Collection, error)
	SaveCollection(ctx context.Context, col domain.Collection) (domain.Collection, error)
	DeleteCollection(ctx context.Context, id string) error

	ListFolders(ctx context.Context) ([]domain.Folder, error)
	SaveFolder(ctx context.Context, folder domain.Folder) (domain.Folder, error)
	DeleteFolder(ctx context.Context, id string) error

	ListRequests(ctx context.Context) ([]domain.Request, error)
	SaveRequest(ctx context.Context, req domain.Request) (domain.Request, error)
	DeleteRequest(ctx context.Context, id string) error

	ListExamples(ctx context.Context, requestID string) ([]domain.RequestExample, error)
	SaveExample(ctx context.Context, ex domain.RequestExample) (domain.RequestExample, error)
	DeleteExample(ctx context.Context, id string) error

	ListEnvironments(ctx context.Context) ([]domain.Environment, error)
	SaveEnvironment(ctx context.Context, env domain.Environment) (domain.Environment, error)
	DeleteEnvironment(ctx context.Context, id string) error

	ListSchematicaInstances(ctx context.Context) ([]domain.SchematicaInstance, error)
	SaveSchematicaInstance(ctx context.Context, inst domain.SchematicaInstance) (domain.SchematicaInstance, error)
	DeleteSchematicaInstance(ctx context.Context, id string) error
}

// HistoryStore manages bounded request execution history with automatic eviction
// beyond the configured retention limit (preserving pinned entries).
type HistoryStore interface {
	RecordHistory(ctx context.Context, entry domain.HistoryEntry, maxEntries int) error
	// ListHistory returns light entries: no request snapshot and no response.
	ListHistory(ctx context.Context, limit int) ([]domain.HistoryEntry, error)
	// GetHistory returns one entry with its request snapshot and response.
	GetHistory(ctx context.Context, id string) (domain.HistoryEntry, error)
	ToggleHistoryPin(ctx context.Context, id string) (domain.HistoryEntry, error)
	ClearHistory(ctx context.Context) error
}

// SettingsStore persists and retrieves user preferences.
type SettingsStore interface {
	GetSettings(ctx context.Context) (domain.UserSettings, error)
	SaveSettings(ctx context.Context, settings domain.UserSettings) (domain.UserSettings, error)
}

// ErrSecretNotFound is returned when a secret key does not exist in SecretStore.
var ErrSecretNotFound = errors.New("secret not found")

// SecretStore abstracts OS Keychain and external secret vault integrations.
type SecretStore interface {
	GetSecret(ctx context.Context, key string) (string, error)
	SetSecret(ctx context.Context, key string, value string) error
	DeleteSecret(ctx context.Context, key string) error
}

// RequestExecutor executes an HTTP request with resolved variable scopes and returns
// response data, timing waterfall, redirect hops, and wire audit details.
type RequestExecutor interface {
	Execute(ctx context.Context, req domain.Request, scopes domain.VariableScope) (domain.ExecutionResult, error)
}

// ScriptRunner executes pre-request and post-response JavaScript assertions in a sandbox.
type ScriptRunner interface {
	RunPreRequest(ctx context.Context, script string, req domain.Request, env map[string]string) (map[string]string, []string, error)
	RunTestScript(ctx context.Context, script string, res domain.ExecutionResult, env map[string]string) domain.ScriptOutput
}

// PreRequestResult is what a pre-request script produced: the (possibly modified) request that
// will be sent, the environment variables it set, and its console output.
type PreRequestResult struct {
	Request    domain.Request
	EnvUpdates map[string]string
	Logs       []string
}

// RequestMutatingScriptRunner is an optional capability of a ScriptRunner: pre-request scripts
// that may change the outgoing request (headers, URL, body), for example to sign it.
type RequestMutatingScriptRunner interface {
	RunPreRequestScript(ctx context.Context, script string, req domain.Request, env map[string]string) (PreRequestResult, error)
}

// FileSaver asks the user where to put a file (a native "Save as" dialog) and writes it there.
// The path never comes from the caller, so the UI cannot direct a write to an arbitrary location.
// It returns an empty path and no error when the user cancels.
type FileSaver interface {
	SaveFile(ctx context.Context, suggestedName string, data []byte) (path string, err error)
}

// BundleSaver is an optional capability of a WorkspaceStore: persist a set of related entities
// atomically, so a failed import never leaves a half-written collection behind.
type BundleSaver interface {
	SaveBundle(ctx context.Context, bundle WorkspaceBundle) error
}

// LoadTestReportStore is an optional capability of a WorkspaceStore for persisting named
// load test reports.
type LoadTestReportStore interface {
	ListLoadTestReports(ctx context.Context) ([]domain.SavedLoadTestReport, error)
	SaveLoadTestReport(ctx context.Context, saved domain.SavedLoadTestReport) (domain.SavedLoadTestReport, error)
	DeleteLoadTestReport(ctx context.Context, id string) error
}

// EntityLookup is an optional capability of a WorkspaceStore: fetch one entity by ID without
// reading the whole table. Each method returns (nil, nil) when the entity does not exist.
type EntityLookup interface {
	GetCollection(ctx context.Context, id string) (*domain.Collection, error)
	GetFolder(ctx context.Context, id string) (*domain.Folder, error)
	GetRequest(ctx context.Context, id string) (*domain.Request, error)
}

// WorkspaceBundle groups entities that must be written together.
type WorkspaceBundle struct {
	Collections  []domain.Collection
	Folders      []domain.Folder
	Requests     []domain.Request
	Environments []domain.Environment
}

// Backuper is an optional capability of a WorkspaceStore: write a consistent copy of the workspace to path.
type Backuper interface {
	BackupTo(ctx context.Context, path string) error
}

// SecretStoreStatus is an optional capability of a SecretStore: report whether it fell back to a
// weaker storage than the OS keychain.
type SecretStoreStatus interface {
	Degraded() bool
}

// ExternalSecretResolver expands references such as vault://, op:// and awssm:// into secret values.
type ExternalSecretResolver interface {
	Resolve(ctx context.Context, ref string) (string, error)
	ClearCache()
}

// CookieJar manages the workspace session cookies kept by a RequestExecutor.
type CookieJar interface {
	ListCookies() []domain.WorkspaceCookie
	DeleteCookie(cookieDomain, path, name string)
	Clear()
}

// AgentAuditStore persists recent agent command attempts for inspection in Settings.
type AgentAuditStore interface {
	RecordAgentAudit(ctx context.Context, entry domain.AgentAuditEntry, maxEntries int) error
	ListAgentAudit(ctx context.Context, limit int) ([]domain.AgentAuditEntry, error)
}

// EventBus broadcasts domain change events so the desktop UI refreshes affected slices live.
type EventBus interface {
	Emit(ev domain.ChangeEvent)
	Subscribe() (<-chan domain.ChangeEvent, func())
}

// SessionLister reports currently connected agent sessions for Settings > Agents (MCP).
type SessionLister interface {
	List() []domain.AgentSession
	DisconnectAll() int
}

// AgentHTTPStatusProvider reports the state of the loopback HTTP MCP server.
type AgentHTTPStatusProvider interface {
	Status() domain.AgentHTTPStatus
}

// UpdateChecker looks up the newest published TAPA release.
type UpdateChecker interface {
	Latest(ctx context.Context) (domain.ReleaseInfo, error)
}

// URLOpener opens a web address in the user's default browser. Only the host process holds one;
// the UI can ask for the release page but never hands over an address of its own.
type URLOpener interface {
	OpenURL(url string) error
}

// FilePicker asks the user to choose an existing file (a native "Open" dialog). The path never
// comes from the caller. It returns an empty path and no error when the user cancels.
type FilePicker interface {
	PickFile(ctx context.Context, title string, extensions []string) (path string, err error)
}

// FolderOpener shows a folder in the system file manager. Only the host process holds one.
type FolderOpener interface {
	OpenFolder(path string) error
}

// RestoreStager is an optional capability of a WorkspaceStore: check a backup file and stage it
// to replace the database the next time the app starts.
type RestoreStager interface {
	StageRestore(ctx context.Context, src string) error
}
