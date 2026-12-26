package ports

import (
	"context"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// Realtime owns live WebSocket, SSE, Socket.IO and MQTT sessions.
type Realtime interface {
	ConnectWebSocketWithOptions(ctx context.Context, rawURL string, headers map[string]string, opts domain.StreamConnectOptions) (domain.StreamSession, error)
	SendWebSocket(ctx context.Context, sessionID string, payload string) (domain.StreamSession, error)
	ConnectSSEWithOptions(ctx context.Context, rawURL string, headers map[string]string, opts domain.StreamConnectOptions) (domain.StreamSession, error)
	ConnectSocketIOWithOptions(ctx context.Context, rawURL string, namespace string, authJSON string, headers map[string]string, opts domain.StreamConnectOptions) (domain.StreamSession, error)
	EmitSocketIO(ctx context.Context, sessionID, event, payload string) (domain.StreamSession, error)
	ConnectMQTTWithOptions(ctx context.Context, brokerURL, clientID, username, password string, opts domain.StreamConnectOptions) (domain.StreamSession, error)
	SubscribeMQTT(ctx context.Context, sessionID string, topic string, qos int) (domain.StreamSession, error)
	PublishMQTT(ctx context.Context, sessionID string, topic string, payload string, qos int, retain bool) (domain.StreamSession, error)
	GetSession(sessionID string) (domain.StreamSession, error)
	GetSessionSince(sessionID string, sinceCount int) (domain.StreamSession, error)
	Disconnect(sessionID string) (domain.StreamSession, error)
	CloseAll()
}

// MockServer serves saved examples over a local HTTP listener.
type MockServer interface {
	Start(port int, requests []domain.Request, examples []domain.RequestExample) (domain.MockServerStatus, error)
	Stop(ctx context.Context) error
	Status() domain.MockServerStatus
}

// CaptureProxy records traffic passing through a local forward proxy.
type CaptureProxy interface {
	Start(port int) (domain.CaptureProxyStatus, error)
	Stop(ctx context.Context) error
	Clear() domain.CaptureProxyStatus
	Status() domain.CaptureProxyStatus
	SnapshotRequests(ids []string, collectionID string) []domain.Request
}

// GRPCClient discovers and invokes gRPC methods by reflection or a .proto file.
type GRPCClient interface {
	DiscoverServices(ctx context.Context, target, protoContent string, useTLS, insecureTLS bool) ([]domain.GRPCMethodInfo, error)
	InvokeUnary(ctx context.Context, req domain.GRPCInvokeRequest) (domain.GRPCInvokeResult, error)
}

// SchematicaClient talks to a Schematica instance.
type SchematicaClient interface {
	CheckHealth(ctx context.Context, baseURL, token string) (bool, error)
	ListProjects(ctx context.Context, baseURL, token string) ([]domain.SchematicaProject, error)
	PullProjectContract(ctx context.Context, baseURL, projectID, token string) (domain.Collection, []domain.Folder, []domain.Request, *domain.Environment, error)
	PushExampleFeedback(ctx context.Context, baseURL, projectID, endpointID, token string, ex domain.RequestExample) error
	ListNotes(ctx context.Context, baseURL, projectID, endpointID, token string) ([]domain.SchematicaNote, error)
	PostNote(ctx context.Context, baseURL, projectID, endpointID, token, body string) (domain.SchematicaNote, error)
	DiffRequests(local, remote []domain.Request) []domain.ContractDiffEntry
}

// BYOBSync talks to a self-hosted sync endpoint and encrypts bundles for it.
type BYOBSync interface {
	Push(ctx context.Context, endpointURL, token string, bundle domain.SyncBundle) error
	Pull(ctx context.Context, endpointURL, token string) (domain.SyncBundle, error)
	Encrypt(bundle domain.SyncBundle, passphrase string) (domain.SyncBundle, error)
	Decrypt(bundle domain.SyncBundle, passphrase string) (domain.SyncBundle, error)
	ComputeConflicts(localCols []domain.Collection, localReqs []domain.Request, localEnvs []domain.Environment, remote domain.SyncBundle) []domain.SyncConflict
}

// ExternalSecrets resolves vault://, op:// and awssm:// references.
type ExternalSecrets interface {
	Resolve(ctx context.Context, original string) (string, error)
	ClearCache()
}

// Interchange converts between TAPA and other API client formats.
type Interchange interface {
	ParseCURL(cmd string) (domain.Request, error)
	ParseOpenAPI(raw []byte, sourceName string) (domain.Collection, []domain.Folder, []domain.Request, *domain.Environment, error)
	FetchOpenAPI(ctx context.Context, specURL string) (domain.Collection, []domain.Folder, []domain.Request, *domain.Environment, error)
	ParsePostman(raw []byte) (domain.Collection, []domain.Folder, []domain.Request, error)
	ParseBruno(raw, fileName string) (domain.Request, error)
	ParseHAR(raw []byte) (domain.Collection, []domain.Request, error)
	ParseInsomnia(raw []byte) (domain.Collection, []domain.Folder, []domain.Request, error)
	ParseWSDL(raw []byte, sourceName string) (domain.Collection, []domain.Request, *domain.Environment, error)
	FetchWSDL(ctx context.Context, wsdlURL string) (domain.Collection, []domain.Request, *domain.Environment, error)
	ParseArchive(raw []byte) (domain.TapaArchive, error)
	ExportArchive(cols []domain.Collection, folders []domain.Folder, reqs []domain.Request, envs []domain.Environment, examples []domain.RequestExample) (string, error)
	ExportPostman(col domain.Collection, folders []domain.Folder, reqs []domain.Request) (string, error)
	ExportOpenAPI(col domain.Collection, reqs []domain.Request) (string, error)
	ExportOpenAPIYAML(col domain.Collection, reqs []domain.Request) (string, error)
	ParseDotEnv(raw string) []domain.KeyValue
	ExportDotEnv(env domain.Environment, includeSecrets bool) string
}

// HTTPTools holds request-adjacent utilities: code generation, OAuth 2.0 PKCE, GraphQL
// introspection, JSON filtering and load tests.
type HTTPTools interface {
	GenerateCode(target string, req domain.Request, scopes domain.VariableScope) (string, error)
	StartOAuth2PKCE(ctx context.Context, params domain.OAuth2PKCEParams) (string, error)
	IntrospectGraphQL(ctx context.Context, exec RequestExecutor, req domain.Request, scopes domain.VariableScope) (domain.GraphQLSchemaSummary, error)
	FilterJSON(rawJSON, queryExpr string) (string, error)
	PrettyFormatJSON(raw string) (string, error)
	ResponseID(res domain.ExecutionResult) string
	RunLoadTest(ctx context.Context, exec RequestExecutor, req domain.Request, scopes domain.VariableScope, cfg domain.LoadTestConfig) (domain.LoadTestReport, error)
	RunLoadTestWithProgress(ctx context.Context, exec RequestExecutor, req domain.Request, scopes domain.VariableScope, cfg domain.LoadTestConfig, onProgress func(domain.LoadTestReport)) (domain.LoadTestReport, error)
}

// StorageProbe checks that a remote storage backend is reachable and locates the local data folder.
type StorageProbe interface {
	TestPostgres(ctx context.Context, dsn string) error
	// DataDir returns the per-user folder holding the database, backups and fallback secrets.
	DataDir() (string, error)
}

// CookieStore lists and edits the cookies a request executor keeps between sends.
type CookieStore interface {
	ListCookies() []domain.WorkspaceCookie
	DeleteCookie(domain, path, name string)
	Clear()
}

// CookieOwner is implemented by request executors that keep a cookie jar.
type CookieOwner interface {
	CookieStore() CookieStore
}
