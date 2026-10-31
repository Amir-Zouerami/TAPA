package domain

// DefaultWorkspaceID identifies the built-in workspace backed by the root database file.
const DefaultWorkspaceID = "default"

// WorkspaceProfile describes an isolated TAPA workspace with its own database and secret scope.
type WorkspaceProfile struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Color     string `json:"color,omitempty"`
	CreatedAt string `json:"createdAt"`
}

// WorkspaceListState reports all registered workspaces and which one is currently active.
type WorkspaceListState struct {
	ActiveID string             `json:"activeId"`
	Profiles []WorkspaceProfile `json:"profiles"`
}
