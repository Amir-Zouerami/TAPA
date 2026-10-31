package domain

// ChangeTopic identifies which slice of workspace state changed so the UI can refresh narrowly.
type ChangeTopic string

const (
	TopicCollections  ChangeTopic = "collections"
	TopicRequests     ChangeTopic = "requests"
	TopicEnvironments ChangeTopic = "environments"
	TopicHistory      ChangeTopic = "history"
	TopicSettings     ChangeTopic = "settings"
	TopicWorkspaces   ChangeTopic = "workspaces"
	TopicAgents       ChangeTopic = "agents"
)

// ChangeEvent is emitted whenever a service mutates state or an agent session connects/disconnects.
type ChangeEvent struct {
	Topic       ChangeTopic `json:"topic"`
	WorkspaceID string      `json:"workspaceId,omitempty"`
	EntityID    string      `json:"entityId,omitempty"`
	Action      string      `json:"action,omitempty"`
	Source      string      `json:"source,omitempty"`
}
