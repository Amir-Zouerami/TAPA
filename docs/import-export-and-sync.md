# Import, Export & Sync

Bring existing API definitions and collections into TAPA in seconds, back them up locally, or sync through a server you control.

![OpenAPI and Sync](images/sync-dark.png)

## Supported Formats

| Format | Import | Export |
| --- | --- | --- |
| **cURL** | Yes (including pasting directly in URL bar) | Yes (including `-X QUERY`) |
| **Postman v2.1** | Yes (with collection, folder & request scripts) | Yes |
| **Insomnia v4** | Yes | — |
| **Bruno** | Yes | — |
| **HAR** | Yes | — |
| **OpenAPI 3.x** | Yes (including `query` operations & response schemas) | Yes |
| **WSDL / SOAP** | Yes | — |
| **`.tapa` Archive** | Yes | Yes |
| **`.env`** | Yes | Yes (secrets off by default) |

OpenAPI imports attach each endpoint's **response schema** to the request, powering autocomplete in the visual test builder and typed `Tapa.response.json()` in the Monaco script editor.

## Storage Backends

- **SQLite (default):** Local per-workspace database with WAL mode, `busy_timeout(5000)`, and atomic versioned migrations.
- **PostgreSQL:** Optional shared backend configured in **Settings → Storage & history** (DSN stored in the OS keychain).

## BYOB Sync (Bring Your Own Backend)

Sync your workspace with any self-hosted HTTP server implementing the simple `/sync/push` and `/sync/pull` endpoints:

- **Optional end-to-end encryption:** Seals workspace bundles with AES-256-GCM and PBKDF2-SHA256 (600,000 iterations) with authenticated revision metadata and replay protection.
- **Atomic replay floor:** Persisted via temp-file + rename so crashes never reset replay protection.
- **Conflict summaries:** Compares local and remote collections, folders, requests, and environments side-by-side when divergence occurs.

## Agents (MCP)

TAPA exposes its command registry over both local IPC (`tapa-cli`), stdio MCP (`tapa-cli mcp`), and an optional loopback-only streamable HTTP MCP server protected by a bearer token.

![Settings — Agents (MCP)](images/settings-agents-dark.png)

See [`docs/AGENTS.md`](AGENTS.md) for scopes, live kill switch behavior, audit logging, and client configuration snippets.
