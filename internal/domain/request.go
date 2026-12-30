package domain

import "time"

// HTTPMethod represents an HTTP request verb.
type HTTPMethod string

const (
	MethodGET     HTTPMethod = "GET"
	MethodQUERY   HTTPMethod = "QUERY"
	MethodPOST    HTTPMethod = "POST"
	MethodPUT     HTTPMethod = "PUT"
	MethodPATCH   HTTPMethod = "PATCH"
	MethodDELETE  HTTPMethod = "DELETE"
	MethodOPTIONS HTTPMethod = "OPTIONS"
	MethodHEAD    HTTPMethod = "HEAD"
)

// IsSafe reports whether the HTTP method is safe to repeat without side effects (including QUERY).
func (m HTTPMethod) IsSafe() bool {
	switch m {
	case MethodGET, MethodHEAD, MethodOPTIONS, MethodQUERY:
		return true
	default:
		return false
	}
}

// IsIdempotent reports whether repeating the HTTP method yields the same server state.
func (m HTTPMethod) IsIdempotent() bool {
	switch m {
	case MethodGET, MethodHEAD, MethodOPTIONS, MethodQUERY, MethodPUT, MethodDELETE:
		return true
	default:
		return false
	}
}

// BodyFormat identifies how a request payload is encoded.
type BodyFormat string

const (
	BodyNone       BodyFormat = "none"
	BodyJSON       BodyFormat = "json"
	BodyXML        BodyFormat = "xml"
	BodyGraphQL    BodyFormat = "graphql"
	BodyFormData   BodyFormat = "form-data"
	BodyURLEncoded BodyFormat = "x-www-form-urlencoded"
	BodyRaw        BodyFormat = "raw"
	BodyBinary     BodyFormat = "binary"
)

// AuthType selects the authentication scheme applied before transport.
type AuthType string

const (
	AuthInherit  AuthType = "inherit"
	AuthNone     AuthType = "none"
	AuthBearer   AuthType = "bearer"
	AuthBasic    AuthType = "basic"
	AuthAPIKey   AuthType = "apikey"
	AuthOAuth2   AuthType = "oauth2"
	AuthDigest   AuthType = "digest"
	AuthAWSSigV4 AuthType = "awssigv4"
)

// AuthConfig holds credentials and scheme parameters for a request, folder, or collection.
type AuthConfig struct {
	Type           AuthType `json:"type"`
	BearerToken    string   `json:"bearerToken,omitempty"`
	BasicUsername  string   `json:"basicUsername,omitempty"`
	BasicPassword  string   `json:"basicPassword,omitempty"`
	APIKeyName     string   `json:"apiKeyName,omitempty"`
	APIKeyValue    string   `json:"apiKeyValue,omitempty"`
	APIKeyIn       string   `json:"apiKeyIn,omitempty"` // "header" or "query"
	OAuth2Token    string   `json:"oauth2Token,omitempty"`
	OAuth2AuthURL  string   `json:"oauth2AuthUrl,omitempty"`
	OAuth2TokenURL string   `json:"oauth2TokenUrl,omitempty"`
	OAuth2ClientID string   `json:"oauth2ClientId,omitempty"`
	OAuth2Secret   string   `json:"oauth2Secret,omitempty"`
	OAuth2Scope    string   `json:"oauth2Scope,omitempty"`
	DigestUsername string   `json:"digestUsername,omitempty"`
	DigestPassword string   `json:"digestPassword,omitempty"`
	AWSAccessKey   string   `json:"awsAccessKey,omitempty"`
	AWSSecretKey   string   `json:"awsSecretKey,omitempty"`
	// AWSSessionToken is required for temporary credentials (SSO, assumed roles, STS).
	AWSSessionToken string `json:"awsSessionToken,omitempty"`
	AWSRegion       string `json:"awsRegion,omitempty"`
	AWSService      string `json:"awsService,omitempty"`
}

// KeyValue represents a toggleable query parameter, header, cookie, or variable entry.
type KeyValue struct {
	ID          string `json:"id"`
	Key         string `json:"key"`
	Value       string `json:"value"`
	Enabled     bool   `json:"enabled"`
	IsSecret    bool   `json:"isSecret,omitempty"`
	Description string `json:"description,omitempty"`
}

// MultipartField represents a single field or file attachment in multipart/form-data.
type MultipartField struct {
	ID          string `json:"id"`
	Key         string `json:"key"`
	Value       string `json:"value"`
	FieldType   string `json:"fieldType"` // "text" or "file"
	FilePath    string `json:"filePath,omitempty"`
	ContentType string `json:"contentType,omitempty"`
	Enabled     bool   `json:"enabled"`
}

// GraphQLBody holds a GraphQL query document and JSON variables payload.
type GraphQLBody struct {
	Query     string `json:"query"`
	Variables string `json:"variables"`
}

// Request models a saved or ad-hoc HTTP request with transport, auth, and scripting settings.
type Request struct {
	ID              string           `json:"id"`
	CollectionID    string           `json:"collectionId"`
	FolderID        string           `json:"folderId,omitempty"`
	Name            string           `json:"name"`
	Description     string           `json:"description,omitempty"`
	Method          HTTPMethod       `json:"method"`
	URL             string           `json:"url"`
	QueryParams     []KeyValue       `json:"queryParams"`
	PathParams      []KeyValue       `json:"pathParams"`
	Headers         []KeyValue       `json:"headers"`
	Cookies         []KeyValue       `json:"cookies"`
	Auth            AuthConfig       `json:"auth"`
	BodyFormat      BodyFormat       `json:"bodyFormat"`
	Body            string           `json:"body"`
	GraphQL         GraphQLBody      `json:"graphQL"`
	FormData        []MultipartField `json:"formData"`
	BinaryFilePath  string           `json:"binaryFilePath,omitempty"`
	TimeoutMs       int              `json:"timeoutMs"`
	FollowRedirects bool             `json:"followRedirects"`
	MaxRedirects    int              `json:"maxRedirects"`
	StripReferer    bool             `json:"stripReferer"`
	VerifySSL       bool             `json:"verifySsl"`
	CACertPath      string           `json:"caCertPath,omitempty"`
	ClientCertPath  string           `json:"clientCertPath,omitempty"`
	ClientKeyPath   string           `json:"clientKeyPath,omitempty"`
	ProxyURL        string           `json:"proxyUrl,omitempty"`
	// ProxyOff and ProxyBypass carry the global proxy setting into the executor. They are
	// resolved when a request is sent and are never stored or shown in the UI.
	ProxyOff             bool   `json:"-"`
	ProxyBypass          string `json:"-"`
	AutoEncodeURL        bool   `json:"autoEncodeUrl"`
	PreferHTTP3          bool   `json:"preferHttp3,omitempty"`
	PreRequestScript     string `json:"preRequestScript,omitempty"`
	TestScript           string `json:"testScript,omitempty"`
	Position             int    `json:"position"`
	LifecycleStatus      string `json:"lifecycleStatus,omitempty"`
	SchematicaEndpointID string `json:"schematicaEndpointId,omitempty"`
	// ResponseSchema is the JSON Schema (as text) of the success response, taken from an imported
	// OpenAPI document. It feeds the test builder's field picker and the editor's response types.
	ResponseSchema string    `json:"responseSchema,omitempty"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// TimingWaterfall captures per-phase network latencies in milliseconds.
type TimingWaterfall struct {
	DNSLookupMs    float64 `json:"dnsLookupMs"`
	TCPConnectMs   float64 `json:"tcpConnectMs"`
	TLSHandshakeMs float64 `json:"tlsHandshakeMs"`
	TTFBMs         float64 `json:"ttfbMs"`
	DownloadMs     float64 `json:"downloadMs"`
	TotalMs        float64 `json:"totalMs"`

	// ConnectionReused is true when every connection used by the request came from the pool, so the
	// DNS, TCP and TLS phases are legitimately zero rather than missing.
	ConnectionReused bool `json:"connectionReused"`
}

// RedirectHop records a single HTTP redirect step followed during execution.
type RedirectHop struct {
	URL        string  `json:"url"`
	StatusCode int     `json:"statusCode"`
	DurationMs float64 `json:"durationMs"`
}

// WireAudit records the actual resolved request sent over the network after interpolation and auth.
type WireAudit struct {
	Method      string     `json:"method"`
	URL         string     `json:"url"`
	Headers     []KeyValue `json:"headers"`
	BodyPreview string     `json:"bodyPreview,omitempty"`
}

// AssertionResult captures the outcome of a single post-response test assertion.
type AssertionResult struct {
	Name   string `json:"name"`
	Passed bool   `json:"passed"`
	Error  string `json:"error,omitempty"`
	// Expected and Actual are the compared values as text, and Diff is a unified diff of them,
	// filled in when an assertion that compares two values fails.
	Expected string `json:"expected,omitempty"`
	Actual   string `json:"actual,omitempty"`
	Diff     string `json:"diff,omitempty"`
}

// ScriptOutput aggregates console logs, test assertions, and variable mutations from scripts.
type ScriptOutput struct {
	ConsoleLogs []string          `json:"consoleLogs"`
	Assertions  []AssertionResult `json:"assertions"`
	EnvUpdates  map[string]string `json:"envUpdates,omitempty"`
	ScriptError string            `json:"scriptError,omitempty"`
}

// ExecutionResult holds the outcome of executing an HTTP request.
type ExecutionResult struct {
	StatusCode     int             `json:"statusCode"`
	StatusText     string          `json:"statusText"`
	Protocol       string          `json:"protocol"`
	ContentType    string          `json:"contentType"`
	Headers        []KeyValue      `json:"headers"`
	Cookies        []KeyValue      `json:"cookies"`
	Body           string          `json:"body"`
	BodyTruncated  bool            `json:"bodyTruncated"`
	SizeBytes      int64           `json:"sizeBytes"`
	IsBinary       bool            `json:"isBinary"`
	BodyHexPreview string          `json:"bodyHexPreview,omitempty"`
	Timing         TimingWaterfall `json:"timing"`
	RedirectHops   []RedirectHop   `json:"redirectHops"`
	WireAudit      WireAudit       `json:"wireAudit"`
	// ProxyUsed is the proxy the request went through (credentials removed); empty when direct.
	ProxyUsed    string       `json:"proxyUsed,omitempty"`
	ScriptOutput ScriptOutput `json:"scriptOutput"`
	ExecutedAt   time.Time    `json:"executedAt"`
}

// RequestExample stores a named saved response snapshot attached to a request.
type RequestExample struct {
	ID         string     `json:"id"`
	RequestID  string     `json:"requestId"`
	Name       string     `json:"name"`
	StatusCode int        `json:"statusCode"`
	Headers    []KeyValue `json:"headers"`
	Body       string     `json:"body"`
	CreatedAt  time.Time  `json:"createdAt"`

	// The rest is the snapshot of the exchange at the moment it was saved: what the server
	// answered beyond status, headers and body, and the request as it went over the wire
	// (credentials already redacted by the wire audit). All optional, so examples saved by
	// earlier versions still load.
	StatusText  string          `json:"statusText,omitempty"`
	Protocol    string          `json:"protocol,omitempty"`
	ContentType string          `json:"contentType,omitempty"`
	Cookies     []KeyValue      `json:"cookies,omitempty"`
	SizeBytes   int64           `json:"sizeBytes,omitempty"`
	DurationMs  float64         `json:"durationMs,omitempty"`
	Request     *ExampleRequest `json:"request,omitempty"`
}

// ExampleRequest is the request half of a saved example: what was sent to get the response.
type ExampleRequest struct {
	Method  string     `json:"method"`
	URL     string     `json:"url"`
	Headers []KeyValue `json:"headers,omitempty"`
	Body    string     `json:"body,omitempty"`
}

// WorkspaceCookie represents an RFC 6265 cookie stored in TAPA's persistent session cookie jar.
type WorkspaceCookie struct {
	Domain   string `json:"domain"`
	Path     string `json:"path"`
	Name     string `json:"name"`
	Value    string `json:"value"`
	Expires  string `json:"expires,omitempty"`
	Secure   bool   `json:"secure"`
	HTTPOnly bool   `json:"httpOnly"`
}
