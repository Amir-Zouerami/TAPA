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

### Exporting a collection

On **OpenAPI & Sync**, pick the collection in **Export a collection** (the list has a search box, so it stays easy with many collections), choose **OpenAPI 3.1 JSON**, **OpenAPI 3.1 YAML** or **Postman v2.1 JSON**, and press **Copy export**. The export goes to the clipboard; clear the clipboard afterwards if the content is sensitive.

### Pasting a cURL command

With a cURL command on the clipboard, press `Ctrl+V` (`Cmd+V` on macOS) on the workbench page and it opens as a new request tab. Pasting it into the URL bar fills the current request instead. **OpenAPI & Sync > Import cURL Command** does the same from a text box.

OpenAPI imports attach each endpoint's **response schema** to the request, powering autocomplete in the visual test builder and typed `Tapa.response.json()` in the Monaco script editor.

## Connecting to Schematica

TAPA reads from a self-hosted [Schematica](https://github.com/Amir-Zouerami/schematica-api) 3 server: **Settings → Integrations → Schematica**.

1. Make a Schematica API token for an account that can see the project. A token can do whatever its account can, so give it the role you want TAPA to have (a `viewer` reads, an `editor` may also comment). [Schematica's guide](https://github.com/Amir-Zouerami/schematica-api/blob/main/docs/READING-DATA.md) shows how.
2. Add the server's address and the token. TAPA checks that the address is a Schematica 3 server and that it accepts the token, and says which of the two is wrong.
3. Pull a project. Its current OpenAPI document becomes a collection; pulling again updates it in place and keeps your scripts, auth and variables.

What works today:

- **Pull** a project's contract, and **preview drift** (added, changed and removed endpoints) before pulling again.
- **Notes**: read the comments on an endpoint and add one. Each pulled request remembers its endpoint as `METHOD /path`.
- **Push an example**: on a pulled request's Examples tab, **Push** adds a saved response to that endpoint in Schematica, as a named example under its status code and media type. Credentials are scrubbed first, and the endpoint gets a response for that status code if it had none. It needs a token whose account may edit the project (an `editor` or `owner`); a `viewer` is told so. Schematica refuses a write made against an out-of-date version of the document, so if someone else edits the API while TAPA is pushing, TAPA says so ("Someone else edited this API in Schematica a moment ago, so your push was rejected and nothing was changed") and the push is simply repeated.

Pulling reads a request's form fields (URL-encoded and multipart, file fields included), its query, path, header and cookie values, and any JSON media type (`application/vnd.api+json` and so on) from the document, so what went into Schematica from a `.tapa` archive comes back as it was. A parameter the document gives an example is switched on; one with only a default or an allowed value is filled but off.

TAPA's **Postman v2.1 export** now keeps query rows (disabled ones too) and path values, so a collection exported from TAPA and imported elsewhere, Schematica included, has the same requests. OpenAPI 3.2, which TAPA writes when a request uses `QUERY`, is read by Schematica.

If TAPA cannot use a saved instance, the reason is shown with it: not reachable, not a Schematica 3 server, or token refused.

In the other direction, **Schematica can import a `.tapa` archive**: in a project choose Import → TAPA archive. Folders become tags, requests become operations, saved examples become response examples, base URLs become servers, and environments are created in the project when an owner applies the import. Scripts, tests and transport settings have no place in OpenAPI and are named in the preview.

## Storage Backends

- **SQLite (default):** Local per-workspace database with WAL mode, `busy_timeout(5000)`, and atomic versioned migrations.
- **PostgreSQL:** Optional shared backend configured in **Settings → Your data & storage** (DSN stored in the OS keychain).

## BYOB Sync (Bring Your Own Backend)

Sync your workspace with any self-hosted HTTP server implementing the simple `/sync/push` and `/sync/pull` endpoints:

- **Optional end-to-end encryption:** Seals workspace bundles with AES-256-GCM and PBKDF2-SHA256 (600,000 iterations) with authenticated revision metadata and replay protection.
- **Atomic replay floor:** Persisted via temp-file + rename so crashes never reset replay protection.
- **Conflict summaries:** Compares local and remote collections, folders, requests, and environments side-by-side when divergence occurs.

## Agents (MCP)

TAPA exposes its command registry to AI agents in two ways that share the same tools and permissions: a loopback-only streamable HTTP MCP server built into the app (protected by a bearer token, available while TAPA is open), and stdio MCP through the `tapa-cli` companion (`tapa-cli mcp`, which also works with TAPA closed). `tapa-cli` additionally runs any command from the shell.

![Settings — Agents (MCP)](images/settings-agents-dark.png)

See [`docs/AGENTS.md`](AGENTS.md) for scopes, live kill switch behavior, audit logging, and client configuration snippets.
