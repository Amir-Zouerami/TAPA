# Working with Agents (MCP & CLI)

TAPA exposes its workspace operations to external agents through **one shared command registry** (`internal/commands`). Both the MCP server (`tapa-cli mcp` and the optional loopback streamable-HTTP endpoint) and the CLI (`tapa-cli <command> --json`) are generated from the same registry, so capabilities, schemas, and policy checks stay in sync.

## Architecture

- **Command registry (`internal/commands`)**: Each operation is a typed `Define[In, Out]` command split by domain area (`cmd_*.go`) with explicit `readOnly`, `destructive`, and `idempotent` hints (`hints.go`). Input and output JSON Schemas are derived directly from Go types via `github.com/google/jsonschema-go/jsonschema.For` (the same schema library used by the official MCP Go SDK). Unknown fields and trailing JSON content are rejected with exit code `2`.
- **Single-process IPC with headless fallback (`internal/ipc`)**: When the desktop app is running, `tapa-cli` connects to its local user-only Unix socket (authenticated by a per-session `0o600` token file) and runs commands inside the app process so edits emit live `tapa:change` events and appear immediately in the open window. If the app is not running, `tapa-cli` opens the workspace headless in-process through the same registry.
- **Explicit workspace targeting (`workspaceId`)**: Open workspaces live in a concurrency-safe registry (`internal/services/workspace_registry.go`). Commands accept an optional `workspaceId` to target any registered workspace without mutating the desktop UI's active workspace. `workspaces_switch` is not exposed to agents. Policy checks and audit rows always evaluate against the host workspace.
- **Policy enforcement**: Lives only inside `Registry.Execute`. Privileged host controls (`AttachEventBus`, `AttachSessionLister`, `ResolveAgentHTTPToken`) stay out of the 7 focused Wails services (`WorkspaceDataService`, `ExecutionService`, `ImportExportService`, `SyncService`, `StreamService`, `WorkspaceService`, `HostService`) so the web view cannot call them.
- **Live settings reload**: Every call reads `UserSettings.Agent` from the database, so flipping the kill switch or revoking a scope in **Settings > Agents (MCP)** takes effect immediately and disconnects active IPC/MCP sessions.
- **Audit log**: Every call writes a row to `agent_audit` (time, client name, command, scope, scrubbed summary including `workspaceId`, outcome: `ok`, `denied`, or `error`).
- **Scrubbing (`internal/redact`)**: Response bodies, headers, cookies, script logs, env updates, assertion `expected` / `actual` / `diff` / `error`, stored secret values, and agent-mode CLI failure output are redacted via `internal/redact`.

## Scopes & Safety

Out of the box, agent access is **read-only**:

| Scope | Default | Allows |
| --- | --- | --- |
| `read` | On | List/get workspaces, collections, folders, requests, examples, environments (secrets masked), history, safe settings, Guide, `Tapa` typings |
| `edit` | Off | Create, update, duplicate, and delete requests, collections, folders, environments, variables, imports, safe settings |
| `execute` | Off | Send ad-hoc requests (`requests_send`), execute saved requests (`requests_execute`), run collections (`collections_run`) — explicitly marked `destructive: true` |
| `secrets` | Off | Reveal a single secret value (`environments_reveal_secret`) or export plain secrets (`environments_export` with `includeSecrets: true`) |

Additional safeguards:
- **Kill switch**: `agent.enabled` turns all agent access off immediately and disconnects live clients.
- **Bearer token security**: The optional loopback HTTP MCP server (`127.0.0.1:<port>`) fails closed when disabled or when no token is configured. The bearer token is stored in the OS keychain (`settings:mcp-http-token`) and is never returned by `settings_get` or any other registry command.
- **Safe settings only**: `settings_update` cannot modify `agent`, `storageBackend`, `postgresDsn`, or `proxyUrl`.

## MCP Server (`tapa-cli mcp` & loopback HTTP)

TAPA uses the official Go MCP SDK (`github.com/modelcontextprotocol/go-sdk/mcp` v1.8.0) in `internal/mcp`:

- **Tools**: Generated directly from `internal/commands.Registry` with `ToolAnnotations` (`readOnlyHint`, `destructiveHint`, `idempotentHint`), `OutputSchema` (object outputs), `StructuredContent`, and request cancellation wired to `ctx`.
- **Resources**:
  - `tapa://collections` (JSON, secrets redacted)
  - `tapa://environments` (JSON, secrets masked)
  - `tapa://guide` (Markdown guide)
  - `tapa://typings` (`Tapa` TypeScript declarations)
- **Prompts**:
  - `write_tests_for_response`
  - `explain_failure`
- **Transports**:
  - Stdio (`tapa-cli mcp --client <name>`)
  - Optional loopback streamable-HTTP (`127.0.0.1:<port>` with bearer token), managed by `internal/mcp.HTTPManager` and toggled in **Settings > Agents (MCP)**

Example MCP client config:

```json
{
  "mcpServers": {
    "tapa": {
      "command": "tapa-cli",
      "args": ["mcp", "--client", "claude"]
    }
  }
}
```

## CLI Parity & Exit Codes

Every registry command runs from the shell as:

```sh
tapa-cli collections_list --json
tapa-cli requests_get --args '{"id":"req-123"}' --json
tapa-cli requests_list --args '{"workspaceId":"ws-other"}' --json
tapa-cli requests_send --args '{"method":"GET","url":"https://httpbin.org/get"}' --json --client my-agent
```

The plain `send`, `run` and `collections` commands are for direct user use, not agents: they are not subject to agent policy and print raw output.

```sh
tapa-cli send GET https://httpbin.org/get --json
tapa-cli run "My Collection" --env staging --junit report.xml
```

Stable exit codes:
- `0` — success
- `1` — runtime error or failed assertions
- `2` — invalid arguments / usage error (including unknown JSON fields or trailing content)
- `3` — blocked by policy (kill switch off or missing scope)
