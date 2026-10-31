package domain

import (
	"errors"
	"strings"
	"time"
)

// SyncBundle is a portable workspace payload exchanged with a self-hosted BYOB sync endpoint.
type SyncBundle struct {
	Revision          int64     `json:"revision"`
	SyncedAt          time.Time `json:"syncedAt"`
	Encrypted         bool      `json:"encrypted,omitempty"`
	EncryptionVersion int       `json:"encryptionVersion,omitempty"`
	EncryptedPayload  string    `json:"encryptedPayload,omitempty"`

	Collections  []Collection  `json:"collections"`
	Folders      []Folder      `json:"folders"`
	Requests     []Request     `json:"requests"`
	Environments []Environment `json:"environments"`
}

// IsEmpty reports whether the bundle carries no workspace entities and no ciphertext.
func (b SyncBundle) IsEmpty() bool {
	return b.EncryptedPayload == "" &&
		len(b.Collections) == 0 && len(b.Folders) == 0 &&
		len(b.Requests) == 0 && len(b.Environments) == 0
}

// TapaArchive is the portable JSON interchange format for .tapa workspace backups.
type TapaArchive struct {
	Version      string        `json:"version"`
	ExportedAt   time.Time     `json:"exportedAt"`
	Collections  []Collection  `json:"collections"`
	Folders      []Folder      `json:"folders"`
	Requests     []Request     `json:"requests"`
	Environments []Environment `json:"environments"`

	// Examples are the saved response examples of the requests; absent in older archives.
	Examples []RequestExample `json:"examples,omitempty"`
}

// GraphQLFieldSummary describes a query/mutation/object field discovered via __schema introspection.
type GraphQLFieldSummary struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Args        []string `json:"args"`
	TypeName    string   `json:"typeName"`
}

// GraphQLTypeSummary describes a non-internal GraphQL type. Fields is set for objects and
// interfaces, InputFields for input objects, EnumValues for enums and PossibleTypes for unions
// and interfaces. Scalars carry only a name and kind.
type GraphQLTypeSummary struct {
	Name          string                `json:"name"`
	Kind          string                `json:"kind"`
	Description   string                `json:"description,omitempty"`
	Fields        []GraphQLFieldSummary `json:"fields"`
	InputFields   []GraphQLFieldSummary `json:"inputFields,omitempty"`
	EnumValues    []string              `json:"enumValues,omitempty"`
	PossibleTypes []string              `json:"possibleTypes,omitempty"`
}

// GraphQLSchemaSummary summarizes root types and fields from a GraphQL endpoint.
type GraphQLSchemaSummary struct {
	QueryType        string               `json:"queryType"`
	MutationType     string               `json:"mutationType"`
	SubscriptionType string               `json:"subscriptionType,omitempty"`
	Types            []GraphQLTypeSummary `json:"types"`
}

// OAuth2PKCEParams are the resolved inputs of an OAuth 2.0 authorization-code + PKCE flow.
type OAuth2PKCEParams struct {
	AuthURL      string
	TokenURL     string
	ClientID     string
	ClientSecret string
	Scopes       []string
}

// StreamConnectOptions tunes how a realtime connection is established. The zero value means
// defaults: certificate verification on, no subprotocols, plain GET for SSE.
type StreamConnectOptions struct {
	// Subprotocols are offered in Sec-WebSocket-Protocol (WebSocket only).
	Subprotocols []string

	// InsecureTLS skips TLS certificate verification (self-signed development servers).
	InsecureTLS bool

	// Proxy settings resolved from user preferences (none, custom + bypass, or system default).
	ProxyOff    bool
	ProxyURL    string
	ProxyBypass string

	// Method and Body apply to SSE only; an empty Method means GET.
	Method string
	Body   string
}

// ErrBodyNotCached is returned when the full body for a response id is no longer (or never was) held.
var ErrBodyNotCached = errors.New("full response body is not available (it was evicted or the response was not truncated); re-send the request")

// External secret reference schemes understood by the resolver.
const (
	ExternalSecretSchemeVault = "vault://"
	ExternalSecretSchemeOP    = "op://"
	ExternalSecretSchemeAWS   = "awssm://"
)

// IsExternalSecretRef reports whether value is a reference to an external secret manager.
func IsExternalSecretRef(value string) bool {
	v := strings.TrimSpace(value)

	return strings.HasPrefix(v, ExternalSecretSchemeVault) ||
		strings.HasPrefix(v, ExternalSecretSchemeOP) ||
		strings.HasPrefix(v, ExternalSecretSchemeAWS)
}
