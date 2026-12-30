# TAPA — Feature & Product Specification

> **TAPA (The Actual Postman Alternative)** is a fast, local-first, low-footprint HTTP/API desktop client built with **Wails v3 (Go)** and **React 19 (with React Compiler)**.
>
> **Visual Direction:** **Campfire Lantern** ([01-campfire-lantern.html](designs/01-campfire-lantern.html)) is the chosen design language (Plus Jakarta Sans + JetBrains Mono, Light/Dark modes, per-area accents, calm sidebar, and inline metrics), enriched with all non-conflicting functional features explored across the 6 design proposals.

---

## 1. Core Philosophy & Non-Goals

- **Fast & Lightweight:** Sub-second cold launch, low idle memory, smooth scrolling, and non-blocking handling of large (10–50 MB+) API responses.
- **Local-First & Full Data Ownership:** Everything works locally out of the box using an embedded **SQLite** database (WAL mode) by default, with an optional **PostgreSQL** storage backend for users/teams who prefer Postgres. No forced accounts, no cloud lock-in.
- **Zero Telemetry & No UI AI Bloat:** No tracking, no analytics beacons (the optional, switchable update check only reads GitHub's public latest-release page), and no forced in-app AI chatbots or upsells. *(External AI/agent interoperability is supported cleanly via explicit local interfaces—see Section 10.)*
- **Keyboard-First & Focus-Friendly:** Every common action is reachable from the keyboard via a VSCode/Raycast-style command palette (`Ctrl/Cmd + P`), customizable shortcuts, and a collapsible **Zen Mode** (`Ctrl/Cmd + B`).
- **Cross-Platform Native Feel:** Windows, macOS, and Linux via Wails v3 (with optional responsive mobile exploration later).

---

## 1.1 Storage Backends (SQLite Default + Optional PostgreSQL)

- **Default: Embedded SQLite (WAL Mode):**
  - Zero-config single-file local database with WAL concurrency, full offline ownership, and one-click `.sqlite` backup/export.
- **Optional: PostgreSQL Backend:**
  - Users can switch a workspace (or configure in Preferences) to connect to a local or remote **PostgreSQL** instance via DSN/connection settings (credentials stored securely in the OS Keychain).
  - Backed by a unified repository/migration layer so collections, folders, environments, requests, history, saved examples, and sync metadata behave identically on both SQLite and PostgreSQL.
  - Supports connection health check, automatic schema migration on connect, and fallback/export between SQLite and PostgreSQL.

---

## 2. Workspace, Collections & Organization

- **Collections & Nested Folders:**
  - Unlimited collections and arbitrary-depth nested folders with drag-and-drop reordering.
  - Collection-level metadata (name, markdown description, shared auth, shared headers, collection variables).
  - Multi-workspace support and multiple independent windows (via Wails v3 multi-window API).
  - **List & Visual Endpoint Map Views:** Toggle between the classic tree/list explorer and an interactive **Endpoint Map** (visual node graph of collections, folders/tags, and endpoints with zoom/pan/fit).
- **Tab, Split & Zen Mode Management:**
  - Multi-tab request workbench with dirty-state indicators and persisted session state (`open_tabs`, `selected_tab`).
  - Horizontal or vertical split between Request and Response panes (with responsive collapse on narrow windows).
  - Quick preview tabs vs. pinned tabs, plus **Zen / Focus Mode** (`Ctrl/Cmd + B`) to collapse the sidebar and drive everything via keyboard & command palette.
  - Subtle bottom **Status Bar** showing active storage backend (`SQLite WAL` / `PostgreSQL`), Schematica connection state, active environment, and key shortcut hints.
- **Command Palette & Global Search (`Ctrl/Cmd + P` / `Ctrl/Cmd + K`):**
  - Fuzzy search across requests (method + path + name), collections, environments, history, and app actions.

---

## 3. Environments, Variables & Secrets

- **Variable Scopes & Precedence:**
  - `Request / Local` > `Environment` > `Collection` > `Global`.
  - `{{variable_name}}` interpolation in URLs, path params, query params, headers, auth fields, and bodies.
  - **Dynamic Built-In Generators:** `{{$uuid}}`, `{{$timestamp}}`, `{{$isoTimestamp}}`, `{{$randomInt}}`, `{{$randomEmail}}`, etc., evaluated fresh per request execution.
  - Inline hover/popover showing the resolved value and its source scope; visual highlight for unresolved variables.
- **Secret Management:**
  - Variables marked as `secret` are masked in the UI, excluded from plain-text exports by default, and stored securely via the **OS Keychain** (Secret Service / macOS Keychain / Windows Credential Manager).
  - **External Vault Sync *(Phase 3)*:** Optional read/sync integration with HashiCorp Vault, 1Password CLI/SDK, and AWS Secrets Manager.
- **Environment Tooling:**
  - Quick environment switcher in the top chrome.
  - `.env` import/export and environment cloning/diffing.

---

## 4. Request Builder & Transport Engine (Go Backend)

- **HTTP Methods & Protocols:**
  - Standard methods: `GET`, `POST`, `PUT`, `PATCH`, `DELETE`, `OPTIONS`, `HEAD`, plus custom methods.
  - HTTP/1.1, HTTP/2, and HTTP/3 transport support.
  - **Phase 2 Protocols:** WebSockets (`WS`/`WSS`), Server-Sent Events (SSE), and gRPC (server reflection + `.proto` import).
  - **Phase 3 Protocols:** Socket.IO, MQTT, and SOAP/WSDL.
- **URL, Params & Headers:**
  - Bidirectional sync between URL query string and the structured Query Params table (enable/disable rows, reorder, bulk edit).
  - Automatic path parameter detection (`:id` and `{id}`).
  - Toggleable Headers table with smart autocomplete for standard HTTP headers and content types.
  - Cookie manager / cookie jar per workspace + per-request cookie overrides.
- **Authentication Helpers:**
  - Inherit from parent folder/collection, None, Bearer Token, Basic Auth, API Key (header or query), OAuth 2.0 (Authorization Code + PKCE, Client Credentials), Digest, AWS SigV4.
- **Request Body Formats:**
  - `none`
  - `JSON` / `XML` / `raw` (with syntax highlighting, formatting/prettifying, validation)
  - `GraphQL` (query editor + variables JSON + schema introspection)
  - `x-www-form-urlencoded` (key/value table)
  - `multipart/form-data` (key/value table supporting text and native file picker paths + per-part `Content-Type`)
  - `binary` (stream file directly from disk)
- **Per-Request Transport & TLS Controls:**
  - Custom timeout, follow redirects (on/off + max hops), referrer stripping on redirect, SSL/TLS verification toggle, custom CA / client mTLS certificates, per-request/global proxy settings, automatic URL encoding toggle.
- **Request Cancellation:**
  - In-flight requests can be aborted immediately via Go `context.CancelFunc`.

---

## 5. Response Inspector (Performance-First)

- **Metadata Summary & Inline Metric Strip:**
  - Crisp summary strip showing HTTP status code + protocol version (`HTTP/2`, `HTTP/3`), total duration + TTFB, payload size + content type, and test assertion pass/fail count (`e.g. 4 / 4`).
  - **Visual Timing Waterfall Graph:** Interactive bar breakdown of each network hop/phase—`DNS Lookup`, `TCP Connect`, `TLS Handshake`, `TTFB (Server Wait)`, and `Content Download`—plus redirect hops when `follow_redirects` is enabled.
- **Large Payload Handling:**
  - Heavy parsing, pretty-printing, and search run in the Go backend—only visible slices/virtualized chunks are rendered in the WebView so 10–50 MB+ payloads never freeze the UI.
- **Response Views:**
  - Pretty (JSON/XML/HTML/YAML), Raw, Hex/Binary summary, Rendered Preview (HTML sandbox / Image / PDF).
  - Interactive JSONPath / jq-style live filter bar on JSON responses.
  - Collapsible JSON tree with copy path / copy value.
  - Response Headers, Cookies, and Request Audit (actual wire headers/URL sent after variable substitution).
  - **Response Visualizer *(Phase 2)*:** Render custom HTML/chart/table templates (sandboxed) from structured JSON responses.
- **Code Generation & Export:**
  - Copy any request as `cURL`, `fetch`, `axios`, `Go (net/http)`, `C# (HttpClient)`, `Python (requests)`, or `Rust (reqwest)`.

---

## 6. History, Examples, Scripts & Testing

- **Execution History:**
  - Automatic history recording (timestamp, method, resolved URL, status, timing, size, request/response snapshot) with configurable max retention (e.g., 300–5000 entries) and quick replay/pinning.
- **Saved Examples:**
  - Save any response as a named Example attached to a request (useful for mocking expectations, documentation, or Schematica sync).
- **Pre-Request & Test Scripts:**
  - Lightweight sandboxed scripting (pre-request variable/signature setup, post-response status/schema/JSON assertions) with clear pass/fail test output.
- **Collection Runner:**
  - Run a folder or collection sequentially with an environment, view pass/fail summary, inspect per-request latency/status, export run reports, and optionally push verified examples back to Schematica.
- **Headless CLI Runner *(Phase 2)*:**
  - Standalone CLI (`tapa run <collection> --env <env>`) to execute collections and test suites in terminals and CI/CD pipelines (with JUnit/JSON/exit-code reporting).
- **Local Mock Server *(Phase 2)*:**
  - Spin up a fast local HTTP mock server backed by saved `request_examples` or OpenAPI schemas for offline frontend/integration testing.
- **HTTP Interceptor / Capture Proxy *(Phase 3)*:**
  - Local HTTP/HTTPS capture proxy to inspect and record live browser, CLI, or mobile app traffic directly into TAPA collections.
- **Load & Stress Testing *(Phase 3)*:**
  - Run N concurrent virtual users for a configured duration/iteration count against an endpoint or flow, reporting RPS, error rates, and latency percentiles (p50/p95/p99).

---

## 7. Import, Export & Deep Linking

- **Import & Standalone OpenAPI Docs Explorer:**
  - Paste `cURL` directly into the URL bar or import dialog to auto-populate a request.
  - **Upload / Import OpenAPI (No Schematica Required):** Drop or upload any OpenAPI 3.0 / 3.1 / 3.2 (JSON or YAML) file—or load from a URL—to immediately browse all endpoints, inspect schemas/descriptions/examples, and execute every request inside TAPA without needing a Schematica instance.
  - Postman Collection v2.1 + Environments, Insomnia exports, Bruno (`.bru`), HAR files.
- **Export:**
  - OpenAPI 3.1 (JSON/YAML), Postman v2.1, `.tapa` portable archive, full SQLite database backup.
- **OS Integration:**
  - `.tapa` file association and `tapa://` URI protocol handler for opening requests/workspaces directly.

---

## 8. Sync & External Integrations

### 8.1 BYOB (Bring Your Own Backend) Sync
- Self-hosted sync option adhering to an open, simple HTTP sync contract.
- Local change tracking (`sync_metadata` dirty state + revision timestamps) with a visual conflict-resolution UI ("Keep Local" / "Take Remote" / field diff).
- Optional end-to-end encryption before payloads leave the machine.

### 8.2 Connect to Schematica Instance
TAPA can optionally connect to any reachable self-hosted **Schematica** instance (your API design/documentation workspace), allowing users to browse their Schematica projects and immediately see and execute all their requests inside TAPA—while also supporting standalone OpenAPI file uploads for users without Schematica. *(Note: Full bidirectional sync capabilities require companion API changes on the Schematica side as well.)*

- **Instance Management & Auth:**
  - Add/manage multiple Schematica server URLs (e.g., company internal, staging, personal).
  - Authenticate via personal access token or OAuth/OIDC/GitLab flow; store credentials in the OS Keychain.
  - Connection health indicator, sync status badge, and offline fallback (cached Schematica specs remain runnable locally when offline).
- **Project Discovery & Subscription:**
  - Browse Schematica projects you have access to and link a project to a local TAPA collection.
  - Choose sync mode per linked collection: **Manual Pull**, **Auto-Sync on Open**, or **Read-Only Contract**.
- **Contract Sync (Schematica → TAPA):**
  - Pull OpenAPI specs, endpoint groups/tags, base server URLs (`Server` picker mapped to TAPA environments), component `$ref` schemas, descriptions, and authorized environment variables.
  - Surface Schematica endpoint lifecycle statuses directly inside TAPA (`Draft`, `In Review`, `Published`, `Deprecated`) with clear deprecation warnings before sending.
  - Auto-generate request skeletons and sample payloads from Schematica schemas when an endpoint has no saved local body yet.
  - **Contract Drift & Changelog View:** Highlight when an endpoint in Schematica changed (new required header, altered schema field, deleted route) and show a diff before updating local saved requests (preserving local overrides/tabs).
- **Execution Feedback (TAPA → Schematica, Bidirectional Phase):**
  - Push real observed HTTP response examples (status + headers + sanitized body) from TAPA back to Schematica as endpoint response variants (with secret/header scrubbing before upload).
  - Post or read endpoint notes (`@mentions`, markdown notes) directly from TAPA's request inspector.
  - Deep-link between a TAPA request and its exact endpoint page in Schematica (`tapa://schematica/...` / "Open in Schematica").

---

## 9. Preferences, Themes & Localization

- **Themes:** Light, Dark, and System-matched themes, plus high-contrast / font-size controls for code editors.
- **Bidirectional Text (RTL/LTR):** Proper `unicode-bidi: plaintext` / `bdi` handling for mixed English + Persian/Arabic notes, descriptions, and JSON values.
- **Customizable Keybindings:** User-editable shortcut table for send, new tab, close tab, format body, focus URL, switch environment, toggle sidebar, and command palette.

---

## 10. Agent & AI Interoperability *(Exploratory / Design Direction TBD)*

While TAPA avoids stuffing forced AI chat panels into the UI, TAPA should be **agent-ready** so external AI coding agents and developer tools can work alongside TAPA seamlessly. The exact integration mechanism is still to be decided, with candidate approaches including:

- **Local MCP Server (`tapa mcp`):** Expose collections, environments, OpenAPI contracts, request execution, and recent responses/history as structured MCP tools and resources—letting agents test real APIs through TAPA's saved auth/environments instead of guessing `curl` commands.
- **Machine-Readable CLI (`tapa send --json` / `tapa run --json`):** Let agents execute saved requests, inspect structured timings/headers/bodies, or run collection test suites from a shell.
- **Opt-In Local Loopback / Unix Socket API & Deep Links:** Allow local agent tools to query endpoints, trigger requests, or open pre-populated tabs in the TAPA GUI for human review.
- **Strict Security & Redaction Guardrails:** Explicit user opt-in, scoped read-only vs. execute permissions, and automatic redaction of OS Keychain secrets/tokens so sensitive credentials are never exposed to external prompts or logs.

---

## 11. Phased Delivery Roadmap

| Phase | Scope |
| :--- | :--- |
| **Phase 1 — Core Workbench (MVP)** | Wails v3 + React 19 shell (Campfire Lantern UI), SQLite WAL default + optional PostgreSQL backend, HTTP/1.1–3 request builder, OS Keychain secrets, variables & dynamic generators (`{{$uuid}}`), large-payload response inspector + timing waterfall graph + Wire Audit, history & saved examples, pre/post scripts, Collection Runner, standalone OpenAPI file/URL upload, cURL/Postman/Bruno/HAR import/export, Endpoint Map/List views, Zen mode, Command Palette, BYOB sync foundation, Schematica read/pull sync. |
| **Phase 2 — Automation & Realtime** | WebSockets (`WS`/`WSS`), Server-Sent Events (SSE), gRPC (reflection + `.proto`), **Headless CLI Runner** (`tapa run` for CI/CD), **Local Mock Server**, **Response Visualizer**, full bidirectional Schematica feedback (push observed examples & notes), and initial **Agent/AI interoperability** (e.g. CLI JSON mode / MCP server). |
| **Phase 3 — Advanced Protocols & Infra** | **HTTP Interceptor / Capture Proxy**, **Load & Stress Testing** (VUs & latency percentiles), **External Vault Sync** (HashiCorp Vault, 1Password, AWS Secrets Manager), **Socket.IO / MQTT / SOAP-WSDL**, and responsive mobile exploration. |
