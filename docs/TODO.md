# TAPA: roadmap and TODO

Living tracker for open work only. Tick a box when an item lands and add the date and a one-line note; delete finished sections. Locked-in technical decisions are in `DECISIONS.md`.

Legend: `[ ]` open · `[x]` done · `[~]` in progress

## Source of truth for the UI

- **Design: Campfire Lantern 2.0** (flat, dark default, light mode with identical structure). Lives in the separate `campfire-lantern` repository.
- **Reference mockup: `docs/designs/tapa-app.html`.** Every page, button, menu and dialog in it is a product requirement. Where the mockup fakes behaviour, the product does the real thing.

## Product rules

- TAPA is an HTTP client. We do not police what users send to their own servers: no guard rails for third-party servers (no production protection, no rate limits on outgoing traffic).
- Nothing has shipped. No backward compatibility, shims, deprecated aliases or migration code. Delete what you replace.

## Done

Foundation, restyle, keyboard system, workspaces, environment export, QUERY, test engine, faker, proxy setting, command registry with MCP and CLI, Settings > Agents, Postman script compatibility, hexagonal package layering with an architecture test, CSP, CI and release workflows, brand icons and mascot moods.

## Open

- [ ] Tests: run a single request's tests from the builder without sending (needs a saved example response); "generate tests from the response" button; `expect.soft` and `poll`; per-test retry in the collection runner.
- [ ] Monaco intellisense for scripts: typings exist; verify parameter hints, hover docs and diagnostics in the real window.
- [ ] Collection runner should treat QUERY as safe and retryable.
- [ ] Realtime sockets (MQTT, gRPC) ignore the proxy choice.
- [ ] Windows and macOS proxy lookups only unit-tested on Linux (covered by the CI platform jobs).
- [~] Schematica integration (E7). Done: TAPA's client speaks Schematica 3's `/api/v3` (token check, paged project list, pull the project's OpenAPI document, drift preview, notes as comments), push of saved examples, endpoints are named `METHOD /path` on both sides, and Schematica imports `.tapa` archives (requests, examples, servers, environments). Pushing saved examples back works (`PUT …/operation-responses/{method}/{status}/examples?path=…` with `If-Match`, creating the response first when the endpoint lacks one). Open: drift states in the UI beyond added/changed/removed, shared types for tests, session sign-in instead of tokens.
- [x] Brand: mascot moods (thinking, error, sleeping) in `TappyMascot`, used in the response pane, history empty state and error boundary; app icons generated from `docs/brand/logo.svg` (PNG, `.ico`, `.icns`). The macOS `Assets.car` is rebuilt by `task darwin:package` on a Mac.
- [~] Real-window checks: CSP (set by the Go asset server; verified in Chromium, no violations), `{{variable}}` autocomplete and light mode on every page are done. Native Save dialog, file picker and drag and drop still need a person at the real window.
- [ ] Real 1Password / AWS lookups and MQTT live tests (Postgres is covered in CI).
- [ ] Windows and macOS packaging check (builds ship unsigned).
- [x] License: Apache-2.0 with a `NOTICE` file. Unsigned release workflow is in `.github/workflows/release.yml`.
- [ ] Manual click-through by the user, only after all phases and reviews.

## Build notes

- Desktop binary: `cd frontend && npm run build`, then `go build -o bin/TAPA .` from the repo root.
- CLI: `go build -o bin/tapa-cli ./cmd/tapa`.
- Go checks: scope to `./internal/... ./cmd/...` (never `./...` at the root).
- Regenerate bindings from the repo root: `wails3 generate bindings -ts -d frontend/bindings`.
- Typings for agents: after changing `frontend/src/shared/lib/scriptTypings.ts`, run `cd frontend && UPDATE_AGENT_CONTENT=1 npx vitest run src/shared/lib/scriptTypings.test.ts` to rewrite `internal/commands/content/typings.d.ts`.
- Fake data bundle: after changing `@faker-js/faker` or `frontend/scripts/faker/*`, run `cd frontend && npm run build:faker`. It rewrites `internal/adapters/scripting/faker/bundle.js` and `catalog.json` and the autocomplete copy `frontend/src/shared/lib/fakerCatalog.json`; a Go test fails if the two catalogs differ. Commit the generated files.
- Assertion engine bundle: after changing `@vitest/expect`, `chai` or `frontend/scripts/expect/*`, run `cd frontend && npm run build:expect` (rewrites `internal/adapters/scripting/expectengine/bundle.js`). Commit the generated file.
