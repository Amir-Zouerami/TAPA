package domain

// AgentScope classifies what capability a command requires before an agent may run it.
type AgentScope string

const (
	AgentScopeRead    AgentScope = "read"
	AgentScopeEdit    AgentScope = "edit"
	AgentScopeExecute AgentScope = "execute"
	AgentScopeSecrets AgentScope = "secrets"
)

// AgentOutcome records whether an agent command ran, was refused, hit a limit, or failed.
type AgentOutcome string

const (
	AgentOutcomeOK     AgentOutcome = "ok"
	AgentOutcomeDenied AgentOutcome = "denied"
	AgentOutcomeError  AgentOutcome = "error"
)

// DefaultMaxAgentAuditRows caps retained audit rows so the table stays bounded.
const DefaultMaxAgentAuditRows = 500

// DefaultAgentHTTPPort is the default loopback port when streamable-HTTP MCP is enabled.
const DefaultAgentHTTPPort = 18741

// AgentHTTPTokenSecretKey is the keychain entry holding the loopback HTTP MCP bearer token.
const AgentHTTPTokenSecretKey = "settings:mcp-http-token"

// AgentHTTPStatus reports whether the loopback HTTP MCP server is running, for Settings > Agents.
// Error says why it is not, for example when another program already uses the port.
type AgentHTTPStatus struct {
	Running bool   `json:"running"`
	Address string `json:"address,omitempty"`
	Error   string `json:"error,omitempty"`
}

// AgentSettings controls what external agents (MCP server and CLI) may do.
// The defaults are read-only with loopback HTTP disabled.
// HTTPToken is never stored in SQLite plaintext and never returned to agents.
type AgentSettings struct {
	Enabled      bool   `json:"enabled"`
	AllowRead    bool   `json:"allowRead"`
	AllowEdit    bool   `json:"allowEdit"`
	AllowExecute bool   `json:"allowExecute"`
	AllowSecrets bool   `json:"allowSecrets"`
	HTTPEnabled  bool   `json:"httpEnabled,omitempty"`
	HTTPPort     int    `json:"httpPort,omitempty"`
	HTTPToken    string `json:"httpToken,omitempty"`
}

// DefaultAgentSettings returns the safe read-only agent policy used out of the box.
func DefaultAgentSettings() AgentSettings {
	return AgentSettings{
		Enabled:      true,
		AllowRead:    true,
		AllowEdit:    false,
		AllowExecute: false,
		AllowSecrets: false,
		HTTPEnabled:  false,
		HTTPPort:     DefaultAgentHTTPPort,
	}
}

// AgentSession describes a live connected MCP or IPC client shown in Settings > Agents (MCP).
type AgentSession struct {
	ID          string `json:"id"`
	ClientName  string `json:"clientName"`
	Transport   string `json:"transport"`
	ConnectedAt string `json:"connectedAt"`
	LastCallAt  string `json:"lastCallAt"`
	Calls       int    `json:"calls"`
}

// AllowsScope reports whether this policy grants the requested capability.
func (a AgentSettings) AllowsScope(scope AgentScope) bool {
	if !a.Enabled {
		return false
	}

	switch scope {
	case AgentScopeRead:
		return a.AllowRead
	case AgentScopeEdit:
		return a.AllowEdit
	case AgentScopeExecute:
		return a.AllowExecute
	case AgentScopeSecrets:
		return a.AllowSecrets
	default:
		return false
	}
}

// AgentAuditEntry records a single agent command attempt for review in Settings > Agents (MCP).
type AgentAuditEntry struct {
	ID          string       `json:"id"`
	OccurredAt  string       `json:"occurredAt"`
	ClientName  string       `json:"clientName"`
	CommandName string       `json:"commandName"`
	Scope       AgentScope   `json:"scope"`
	Summary     string       `json:"summary"`
	Outcome     AgentOutcome `json:"outcome"`
}
