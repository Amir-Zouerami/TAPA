# TAPA — Engineering & Architecture Decisions

This document records the locked-in technical decisions, coding standards, and architectural constraints for **TAPA**. All new code must adhere to these rules.

---

## 1. Platform & Core Stack
- **Desktop Framework:** **Wails `v3.1.0`** (Go backend + OS WebView).
- **Frontend Framework:** **React 19** with **React Compiler** enabled (`babel-plugin-react-compiler` + `@rolldown/plugin-babel` + `reactCompilerPreset()` in `vite.config.ts`).
- **Visual Design System:** **Campfire Lantern** (`campfire-lantern`), Light & Dark modes, per-area color accents, `Plus Jakarta Sans` + `JetBrains Mono` + `Vazirmatn` (RTL).

---

## 2. TypeScript-Only & Strict Type Safety
- **Zero JS in `src/` Policy:** No `.js`, `.jsx`, `.mjs`, or `.cjs` files in `frontend/src/`—including configuration files (`vite.config.ts`, `eslint.config.ts`, `vitest.config.ts`). **Documented exception:** esbuild/goja bundler entry scripts under `frontend/scripts/` remain plain JS/MJS because they execute directly inside Node/esbuild and goja.
- **Zero `any` Policy:**
  - `tsconfig.json`: `"allowJs": false`, `"strict": true`, `"noImplicitAny": true`, `"noUncheckedIndexedAccess": true`.
  - `eslint.config.ts`: `typescript-eslint` `strictTypeChecked` + `"@typescript-eslint/no-explicit-any": "error"`.
- **Path Aliasing:** `@/*` maps to `src/*` in both `tsconfig.json` and `vite.config.ts`.
- **Linting & Formatting:**
  - `eslint-plugin-perfectionist` (`perfectionist/sort-imports` sorted by line length).
  - `eslint-plugin-react-hooks` v7+ (enforces Rules of React & React Compiler diagnostics).
  - `prettier` for formatting.

---

## 3. Documentation & Code Quality Standards
- **JSDoc Style (TypeScript):**
  - Write JSDoc comments explaining **what** a module, exported function, hook, store, or non-obvious block does, especially **why** and any **subtle nuances/edge cases**.
  - **Do NOT** write redundant `@param`, `@returns`, or `@type` tags—TypeScript types already document those.
- **No Hacks:** Always solve root causes cleanly using proper abstractions, types, and lifecycle management—no brittle workarounds, magic timeouts, or `as unknown as` escapes.

---

## 4. Performance & Rendering Rules
- **React Performance:**
  - Rely on **React Compiler** for automatic memoization; follow Rules of React strictly (pure render, immutable state updates).
  - Do not keep inactive tab DOM trees or multiple heavy editors mounted; persist inactive tab state in Zustand / SQLite.
  - Virtualize large tables, trees, and multi-megabyte response views (`@tanstack/react-virtual`).
- **Go-Side Heavy Lifting:**
  - Run HTTP transport, compression (`gzip`, `br`, `zstd`), OpenAPI parsing, `jq` filtering, diffing, and large-payload chunking in Go—never ship raw 20 MB+ JSON strings into React state at once.
- **Editor & Syntax Highlighting:**
  - **Editable views:** `monaco-editor` + `@monaco-editor/react` using **one pooled editor instance** (swapping Monaco models on tab switch) and lazy worker loading.
  - **Read-only highlighting:** `shiki` (`shiki/core` + JS engine) for responses, codegen, and Wire Audit.
  - **Default Editor/Syntax Themes:** **Campfire Lantern** (`lantern-dark` and `lantern-light` via `lanternThemes.ts`, `monacoLantern.ts`, and `monacoRegister.ts`—no `@shikijs/monaco` and no `github-*` themes).

---

## 5. Architecture (Clean, Modular, Swappable)
- **Go Backend (Ports & Adapters / Hexagonal):**
  - `internal/domain/` — Pure entities & value objects (zero internal/framework/DB imports).
  - `internal/ports/` — Swappable interfaces (`WorkspaceStore`, `SecretStore`, `RequestExecutor`, `Realtime`, `MockServer`, `CaptureProxy`, `GRPCClient`, `SchematicaClient`, `BYOBSync`, `ExternalSecrets`, `Interchange`, `HTTPTools`, `StorageProbe`, `CookieStore`, `EventBus`, `SessionLister`).
  - `internal/redact/` — Scrubbing, known-secret redaction, and sensitive-header/key detection (shared by history, exports, CLI, IPC, and MCP).
  - `internal/events/` & `internal/agents/` — Change-event bus and live agent session tracker.
  - `internal/adapters/` — Swappable implementations (`sqlite/`, `postgres/`, `keyring/`, `httpx/`, `openapi/`, `schematica/`, `byobsync/`, `extsecrets/`, `grpcx/`, `importers/`, `junit/`, `loadtest/`, `mockserver/`, `proxycapture/`, `realtime/`, `scripting/`, `soap/`, `sqlstore/`, `toolkit/`, `workspaceinit/`).
  - `internal/wiring/` — Composition root assembling concrete adapters into `services.Adapters`.
  - `internal/services/` — Seven focused Wails services (`WorkspaceDataService`, `ExecutionService`, `ImportExportService`, `SyncService`, `StreamService`, `WorkspaceService`, `HostService`) embedding an unexported `*core`, bundled into `Suite` for internal callers (CLI, command registry, IPC, MCP, tests). Imports only `domain`, `ports`, and `redact` — never concrete adapters.
  - `internal/commands/`, `internal/mcp/`, `internal/ipc/` — Typed `Define[In, Out]` command registry with explicit MCP hints and `DisallowUnknownFields`, official `github.com/modelcontextprotocol/go-sdk/mcp@v1.8.0` server (stdio + loopback streamable-HTTP), and local IPC server/client.
  - **Import boundary check:** `internal/architecture/architecture_test.go` fails if any package violates its allowed imports.
- **Frontend (Feature-Sliced & Strictly Layered):**
  - `src/shared/` — `ui/` (Campfire Lantern primitives), `ports/`, `adapters/` (typed Wails bindings split across the 7 service modules), `lib/`, `types/`.
  - `src/features/` — Isolated vertical slices (`workbench/`, `collections/`, `environments/`, `history/`, `schematica/`, `settings/`). Features may import `shared/` only—never cross-import other features (enforced by ESLint).
  - `src/app/` — App shell, layout, command palette, theme/area providers.

---

## 6. Storage & Terminal Strategy
- **Storage:** Embedded **SQLite** (WAL mode via `modernc.org/sqlite`) is the default; **PostgreSQL** (`pgx/v5`) is an optional workspace backend via the shared `WorkspaceStore` port and `goose/v3` migrations. Secrets/credentials live in the **OS Keychain** (`go-keyring`). Use a separate `_dev` database in development mode so dev/testing never pollutes user data.
- **User Control & Bounded History:** Settings must give users full control (editor & UI font sizes, theme, history cap, default request timeout, SSL verification default, redirect behavior, keybindings). Request execution history is **bounded and auto-evicted** (default: **300** entries, configurable in Settings).
- **No TUI:** No terminal UI (`bubbletea` etc.). Terminal & agent workflows are served by `tapa-cli` (`tapa-cli <command> --json`, `tapa-cli mcp`, `tapa-cli send`, `tapa-cli run`) backed by `internal/commands` (typed `Define[In, Out]` registry), `internal/mcp` (official `github.com/modelcontextprotocol/go-sdk/mcp@v1.8.0`), `internal/ipc`, `internal/events`, and `internal/agents`.
- **Script Layer (`Tapa`, Postman compatibility, generated agent content):**
  - TAPA's own global is `Tapa` (the lowercase `tapa` alias was removed everywhere).
  - Imported Postman scripts run through `internal/adapters/scripting/pm_prelude.js` + `pm.go`, which maps `pm.*` (`environment`, `globals`, `collectionVariables`, `variables`, `request`, `response`, `test`, `expect`, `sendRequest`) and legacy globals (`postman.*`, `tests[]`, `responseBody`) onto `Tapa`. All four Postman variable scopes map to the single active TAPA variable set. Unsupported Postman APIs (`setNextRequest`, `pm.cookies`, `pm.visualizer`, `pm.vault`, `require()`) fail loudly with explicit errors.
  - `Tapa.sendRequest` and `pm.sendRequest` (`api_send.go`) run through `GojaRunner.WithExecutor(executor)` (the app's own HTTP executor for proxy, cookies, and TLS settings), capped at 10 requests and 2 MiB bodies per script run. Both `main.go` and `cmd/tapa/main.go` wire `.WithExecutor(executor)`.
  - Agent documentation is generated from one source of truth: `frontend/src/shared/lib/scriptApiDocs.ts` and `scriptTypings.ts` feed `GuideView.tsx`, `ScriptApiReference.tsx`, `internal/commands/content/guide.md` (between `<!-- api:start -->` and `<!-- api:end -->`), and `internal/commands/content/typings.d.ts` via `agentContent.ts` (`npm run generate:agent-content` / `npm run check:generated`).
- **Script Engine Evaluation (`goja` vs QuickJS-on-wazero, measured on `13th Gen Intel i5-13500HX`, `linux/amd64`):**
  - `goja` (`github.com/dop251/goja`):
    - `BenchmarkGoja_SimpleTest-20` (`@vitest/expect` + `Tapa.test`): **10.57 ms/op**, `2.15 MB/op`, `34,850 allocs/op`.
    - `BenchmarkGoja_FakerCall-20` (`Tapa.faker.person.fullName()`): **2.94 ms/op**, `658.8 KB/op`, `9,405 allocs/op`.
    - `BenchmarkGoja_PMScript-20` (`pm.response.to.have.status` + `pm.expect`): **9.54 ms/op**, `2.05 MB/op`, `33,197 allocs/op`.
  - QuickJS-on-wazero (`github.com/fastschema/qjs@v0.0.6` + `github.com/tetratelabs/wazero@v1.9.0`, benchmarked in an isolated temp module):
    - `BenchmarkQJS_EmptyStartup-20`: **5.85 ms/op**, `840 KB/op`, `1,451 allocs/op`.
    - `BenchmarkQJS_ExpectBundleEval-20` (`expectengine/bundle.js`): **108.45 ms/op**, `8.85 MB/op`, `1,463 allocs/op` (~10.3x slower, ~4.1x more memory than `goja`).
    - `BenchmarkQJS_FakerBundleEval-20` (`faker/bundle.js`): **186.17 ms/op**, `21.70 MB/op`, `1,466 allocs/op` (~63x slower, ~33x more memory than `goja`).
    - ES2023 check: `[1,2,3].toReversed().at(0)` returned `3` (QuickJS has broader ES2023 coverage).
  - **Decision:** Keep `goja`. It is zero-CGo pure Go, shares compiled bundles across VMs, and is 10x–63x faster per run with far less memory on TAPA's actual `@vitest/expect` and `@faker-js/faker` bundles. Host-side linear-time `toMatch(RegExp)`, `toMatchSchema`, and `maxAbandonedVMs=4` bound hostile scripts. QuickJS-on-wazero was not added to `go.mod`.

---

## 7. Library Selection & Continuous Evaluation Policy
- **Always Research Before Choosing (Frontend & Backend):** Whenever selecting a dependency for either React/TypeScript or Go, always search for and compare the current best-in-class, actively maintained libraries on performance, bundle/binary footprint, type safety, and ecosystem health rather than picking from memory.
- **No Sunk-Cost Lock-In:** Even for already chosen dependencies in this repo, re-evaluate and migrate when a strictly better library or upstream version clearly improves product quality, speed, or maintainability. Pay the migration cost upfront when warranted rather than settling for a weaker foundation.

---

## 8. Packaging notes
- `build/config.yml` is the source of truth for product metadata, the `tapa://` scheme (`protocols:`) and the `.tapa` file association. Platform files under `build/` are generated from it with `wails3 task common:update:build-assets`.
- That command **overwrites** hand edits. Two Linux additions are not expressible in the config and must be re-applied after regenerating: `build/linux/tapa-mime.xml` (+ its entry in `build/linux/nfpm/nfpm.yaml`) and `application/x-tapa;` in the `MimeType=` line of `build/linux/desktop`.
- The Windows installer uses `build/windows/icon.ico` for the `.tapa` association (`iconName: icon`; `wails_tools.nsh` is edited to match). macOS file-association icons still need an asset.

## Content-Security-Policy and legacy code

- The app CSP is set by `internal/adapters/assetpolicy` as asset-server middleware, so the Vite dev server is unaffected. The visualizer sandbox (`/visualizer.html`) is exempt and carries its own policy; templates reach it through `postMessage`.
- Removed pre-launch compatibility code: the older BYOB payload format, the keyring key-file migration and the Windows roaming-profile database lookup. Nothing has shipped, so none of it had users.

## Database layout

- Workspace entities (collections, requests, environments) are stored as JSON documents next to a few indexed columns; they are always read as a whole, so this is one cheap query.
- History is the one table that grows, so it is split: `request_history` holds only plain columns (what a list reads, indexed on `pinned, executed_at`) and `history_details` holds the request snapshot and response, loaded for one entry at a time and removed by `ON DELETE CASCADE` when the entry is evicted. SQLite and Postgres migrations keep the same shape (a test compares them).

## Versioning and update checks

- The version lives in two places that a test keeps equal: `domain.Version` (shown in Settings → Help & about) and `version` in `build/config.yml` (names the installers). Bump both for a release, then tag `vX.Y.Z`.
- The update check (`internal/adapters/updates`) reads GitHub's latest-release document with no identifying data. It is on by default, switchable in Settings, and the backend skips an automatic check when it is off, so the web view cannot bypass the setting. `OpenReleasePage` takes no argument and only opens a page under `domain.ReleasesURL`.
- There is no auto-install: the builds are unsigned, installers need elevation on Windows and package managers on Linux, and replacing a running binary is fragile. The user is sent to the release page instead.
