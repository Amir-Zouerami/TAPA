# Working with Agents (MCP & CLI)

TAPA exposes its workspace operations to external agents through **one shared command registry** (`internal/commands`). Both the MCP server (`tapa-cli mcp` and the optional loopback streamable-HTTP endpoint) and the CLI (`tapa-cli <command> --json`) are generated from the same registry, so capabilities, schemas, and policy checks stay in sync.

## Connect an agent

**What MCP is.** The Model Context Protocol is the standard way for an AI assistant (Claude, Cursor, VS Code, ...) to use another program. The assistant connects, asks "what tools do you have?", and calls them. TAPA is the server and the assistant is the client. TAPA offers the same tools (list collections, send a request, run a collection, ...) and decides, live, what the assistant may do.

There are two ways to connect, and they use the same tools and the same permissions:

| | **App (HTTP)** | **`tapa-cli` (stdio)** |
| --- | --- | --- |
| What it is | A server built into the desktop app, on `127.0.0.1:<port>`, protected by a bearer token | A small program the assistant starts itself: `tapa-cli mcp` |
| What you need | Only TAPA, open | TAPA **and** `tapa-cli` (see below) |
| TAPA closed | Not available | Works; it opens your workspace itself |
| TAPA open | Works | Works, and it talks to the running app so the changes appear in the window at once |
| Good for | Claude Code, Cursor, VS Code, any client that speaks HTTP MCP | Claude Desktop, and any client that starts a command |
| Set up in | **Settings > Agents (MCP)**: turn on the switch, enable the loopback HTTP server, copy the snippet | **Settings > Agents (MCP)**: pick the `tapa-cli` tab and copy the snippet |

Either way, **Settings > Agents (MCP)** controls it. By default the master switch is on and agents can only **read**; edit, execute and secrets are off, and the loopback HTTP server is off.

### Why there are two programs

- **`tapa`** is the desktop app (window, workbench, built-in HTTP MCP server).
- **`tapa-cli`** is the command-line companion, built from `cmd/tapa`. It has no window. It is what `tapa-cli mcp` (stdio MCP), `tapa-cli send`, `tapa-cli run ... --junit` (CI) and `tapa-cli <command> --json` run on. It reads the same workspace as the app.

### Is the app alone enough?

- **HTTP MCP: yes.** Install and open TAPA, enable it in Settings > Agents (MCP), and paste the snippet into your assistant. It works only while TAPA is open.
- **`tapa-cli mcp`: needs `tapa-cli`.**

| You installed | `tapa-cli` |
| --- | --- |
| Debian / Ubuntu `.deb`, Fedora / openSUSE `.rpm`, Arch package | Included: `/usr/local/bin/tapa-cli` (already on your `PATH`) |
| Windows installer | Included, next to `tapa.exe` in the install folder. Use its full path in the snippet, for example `"command": "C:\\Program Files\\Amir Zouerami\\TAPA\\tapa-cli.exe"`, or add that folder to your `PATH` |
| AppImage, bare Linux binary, Windows portable `.exe` | Not included. Download `tapa-cli_<version>_linux_amd64` or `tapa-cli_<version>_windows_amd64.exe` from the release page, or use HTTP MCP |
| macOS | Not in the zip. Download `tapa-cli_<version>_macos_<arch>` from the release page (unsigned: `xattr -d com.apple.quarantine tapa-cli` once), or use HTTP MCP |

If `tapa-cli` is not on your `PATH`, put its full path in `command`.

### The loopback HTTP server

- Listens on `127.0.0.1` only (this computer; never the network), default port `18741`, path `/mcp`. Change the port in Settings if another program uses it. Settings tells you when the port is taken.
- Every request needs `Authorization: Bearer <token>`. The token is generated in Settings and kept in your OS keychain. Requests whose `Host` is not loopback are rejected, which stops web pages from reaching it.
- It runs only while TAPA is open and only when both the kill switch and the HTTP switch are on.
- An optional `X-TAPA-Client` header names the assistant in the audit log and the connected-clients list.

Example (Claude Code):

```sh
claude mcp add --transport http tapa http://127.0.0.1:18741/mcp \
  --header "Authorization: Bearer <token>" --header "X-TAPA-Client: claude-code"
```

Example (Cursor `mcp.json`):

```json
{
  "mcpServers": {
    "tapa": {
      "url": "http://127.0.0.1:18741/mcp",
      "headers": { "Authorization": "Bearer <token>", "X-TAPA-Client": "cursor" }
    }
  }
}
```

The Settings page fills in your real port and token for you.

## Architecture

- **Command registry (`internal/commands`)**: Each operation is a typed `Define[In, Out]` command split by domain area (`cmd_*.go`) with explicit `readOnly`, `destructive`, and `idempotent` hints (`hints.go`). Input and output JSON Schemas are derived directly from Go types via `github.com/google/jsonschema-go/jsonschema.For` (the same schema library used by the official MCP Go SDK). Unknown fields and trailing JSON content are rejected with exit code `2`.
- **Single-process IPC with headless fallback (`internal/ipc`)**: When the desktop app is running, `tapa-cli` (both `tapa-cli <command>` and `tapa-cli mcp`, decided per call) connects to its local user-only Unix socket (authenticated by a per-session `0o600` token file) and runs commands inside the app process so edits emit live `tapa:change` events and appear immediately in the open window. If the app is not running, `tapa-cli` opens the workspace headless in-process through the same registry, the first time a command needs it.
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
| `edit` | Off | Create, update, duplicate, and delete requests (URL, headers, params, cookies, auth, body, scripts, timeouts), collections (variables, shared headers and auth), folders, examples, environments, variables, imports, safe settings |
| `execute` | Off | Send ad-hoc requests (`requests_send`), execute saved requests (`requests_execute`), run collections (`collections_run`) — explicitly marked `destructive: true` |
| `secrets` | Off | Reveal a single secret value (`environments_reveal_secret`) or export plain secrets (`environments_export` with `includeSecrets: true`) |

Additional safeguards:
- **Kill switch**: `agent.enabled` turns all agent access off immediately and disconnects live clients.
- **Bearer token security**: The optional loopback HTTP MCP server (`127.0.0.1:<port>`) fails closed when disabled or when no token is configured. The bearer token is stored in the OS keychain (`settings:mcp-http-token`) and is never returned by `settings_get` or any other registry command. Settings itself can read the token back (`WorkspaceDataService.RevealAgentHTTPToken`, a method of the web view only) to fill in client snippets; no agent or registry command can.
- **Editing without losing secrets**: agents see credentials masked as `***REDACTED***`. When an update sends a header, parameter, variable or auth field back unchanged, TAPA keeps the stored secret. Lists in updates (`headers`, `queryParams`, `variables`, ...) replace the whole list. Items without `enabled` are enabled, and items need no `id`.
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

Example MCP client config for `tapa-cli` (stdio):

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
