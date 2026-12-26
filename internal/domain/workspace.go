package domain

import "time"

// StorageBackend identifies which database engine backs a workspace.
type StorageBackend string

const (
	StorageSQLite   StorageBackend = "sqlite"
	StoragePostgres StorageBackend = "postgres"
)

// Collection groups folders and requests inside a workspace, with optional shared auth and variables.
type Collection struct {
	ID                   string             `json:"id"`
	Name                 string             `json:"name"`
	Description          string             `json:"description,omitempty"`
	SharedAuth           AuthConfig         `json:"sharedAuth"`
	SharedHeaders        []KeyValue         `json:"sharedHeaders"`
	Variables            []KeyValue         `json:"variables"`
	SchematicaInstanceID string             `json:"schematicaInstanceId,omitempty"`
	SchematicaProjectID  string             `json:"schematicaProjectId,omitempty"`
	SyncMode             SchematicaSyncMode `json:"syncMode,omitempty"`
	Position             int                `json:"position"`
	UpdatedAt            time.Time          `json:"updatedAt"`
}

// Folder organizes requests hierarchically within a collection.
type Folder struct {
	ID            string     `json:"id"`
	CollectionID  string     `json:"collectionId"`
	ParentID      string     `json:"parentId,omitempty"`
	Name          string     `json:"name"`
	Description   string     `json:"description,omitempty"`
	SharedAuth    AuthConfig `json:"sharedAuth"`
	SharedHeaders []KeyValue `json:"sharedHeaders"`
	Position      int        `json:"position"`
	UpdatedAt     time.Time  `json:"updatedAt"`
}

// Environment holds a named variable map for request interpolation.
type Environment struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	IsGlobal  bool       `json:"isGlobal,omitempty"`
	Variables []KeyValue `json:"variables"`
	UpdatedAt time.Time  `json:"updatedAt"`
}

// HistoryEntry records a bounded snapshot of a previously executed request.
type HistoryEntry struct {
	ID                 string     `json:"id"`
	RequestID          string     `json:"requestId,omitempty"`
	Method             HTTPMethod `json:"method"`
	URL                string     `json:"url"`
	ResolvedURL        string     `json:"resolvedUrl,omitempty"`
	StatusCode         int        `json:"statusCode"`
	ResponseStatusText string     `json:"responseStatusText,omitempty"`
	DurationMs         float64    `json:"durationMs"`
	SizeBytes          int64      `json:"sizeBytes"`
	Pinned             bool       `json:"pinned"`
	// RequestSnapshot and Response are the heavy parts of an entry. Lists leave them out;
	// loading a single entry fills them.
	RequestSnapshot string           `json:"requestSnapshot,omitempty"`
	Response        *ExecutionResult `json:"response,omitempty"`
	ExecutedAt      time.Time        `json:"executedAt"`
}

// CollectionRunItem summarizes one executed request inside a Collection Runner batch.
type CollectionRunItem struct {
	// Iteration is the 1-based data row this item ran with; 0 for a run without data.
	Iteration        int               `json:"iteration,omitempty"`
	RequestID        string            `json:"requestId"`
	RequestName      string            `json:"requestName"`
	Method           HTTPMethod        `json:"method"`
	URL              string            `json:"url"`
	StatusCode       int               `json:"statusCode"`
	DurationMs       float64           `json:"durationMs"`
	PassedAssertions int               `json:"passedAssertions"`
	FailedAssertions int               `json:"failedAssertions"`
	Assertions       []AssertionResult `json:"assertions"`
	Error            string            `json:"error,omitempty"`
}

// CollectionRunReport aggregates results across a full collection execution run.
type CollectionRunReport struct {
	CollectionID   string    `json:"collectionId"`
	CollectionName string    `json:"collectionName"`
	EnvironmentID  string    `json:"environmentId,omitempty"`
	StartedAt      time.Time `json:"startedAt"`
	DurationMs     float64   `json:"durationMs"`
	// Iterations is how many data rows the collection ran over; 0 for a plain run.
	Iterations       int                 `json:"iterations,omitempty"`
	TotalRequests    int                 `json:"totalRequests"`
	PassedAssertions int                 `json:"passedAssertions"`
	FailedAssertions int                 `json:"failedAssertions"`
	Cancelled        bool                `json:"cancelled,omitempty"`
	Items            []CollectionRunItem `json:"items"`
}

// WorkspaceSnapshot bundles initial state loaded when the desktop window opens.
type WorkspaceSnapshot struct {
	StorageBackend      StorageBackend       `json:"storageBackend"`
	Collections         []Collection         `json:"collections"`
	Folders             []Folder             `json:"folders"`
	Requests            []Request            `json:"requests"`
	Examples            []RequestExample     `json:"examples"`
	Environments        []Environment        `json:"environments"`
	History             []HistoryEntry       `json:"history"`
	Settings            UserSettings         `json:"settings"`
	SchematicaInstances []SchematicaInstance `json:"schematicaInstances"`
}
