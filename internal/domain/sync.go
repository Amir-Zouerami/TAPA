package domain

import "time"

// SchematicaSyncMode controls how a linked collection synchronizes with Schematica.
type SchematicaSyncMode string

const (
	SchematicaManual   SchematicaSyncMode = "manual"
	SchematicaAuto     SchematicaSyncMode = "auto"
	SchematicaReadOnly SchematicaSyncMode = "readonly"
)

// SchematicaInstance represents a configured self-hosted Schematica server connection.
type SchematicaInstance struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	BaseURL  string `json:"baseUrl"`
	AuthType string `json:"authType"` // "token" or "oauth"
	Healthy  bool   `json:"healthy"`
	// HealthError says why the last check failed: unreachable, not Schematica, token refused.
	HealthError  string    `json:"healthError,omitempty"`
	LastSyncedAt time.Time `json:"lastSyncedAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// SchematicaProject summarizes an API project exposed by a Schematica instance.
type SchematicaProject struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description,omitempty"`
	SpecURL       string `json:"specUrl"`
	EndpointCount int    `json:"endpointCount"`
}

// ContractDiffEntry describes a single endpoint change between local and remote specs.
type ContractDiffEntry struct {
	Kind    string `json:"kind"` // "added", "changed", "removed"
	Method  string `json:"method"`
	Path    string `json:"path"`
	Summary string `json:"summary"`
}

// SyncMetadata tracks local dirty state and remote revisions for BYOB sync.
type SyncMetadata struct {
	EntityType string    `json:"entityType"`
	EntityID   string    `json:"entityId"`
	Revision   int64     `json:"revision"`
	Dirty      bool      `json:"dirty"`
	RemoteHash string    `json:"remoteHash,omitempty"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// SyncConflict represents a divergence between local workspace state and BYOB remote state.
type SyncConflict struct {
	EntityType    string `json:"entityType"`
	EntityID      string `json:"entityId"`
	Name          string `json:"name"`
	LocalSummary  string `json:"localSummary"`
	RemoteSummary string `json:"remoteSummary"`
	DiffText      string `json:"diffText"`
}
