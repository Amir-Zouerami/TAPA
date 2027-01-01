<p align="center"><img src="docs/brand/mascot-tappy.svg" width="132" alt="Tappy, the TAPA mascot"></p>

<h1 align="center">TAPA — The Actual Postman Alternative</h1>

<p align="center">
A fast, local-first desktop API client built with <b>Go (<a href="https://v3.wails.io/">Wails v3</a>)</b>, <b>React 19</b>, and <b>Tailwind v4</b>.<br>
Your APIs. Your machine. No mandatory account, no cloud lock-in.
</p>

<p align="center">
  <img src="docs/images/workbench-dark.png" width="32%" alt="Workbench">
  <img src="docs/images/load-test-dark.png" width="32%" alt="Load and stress test">
  <img src="docs/images/settings-agents-dark.png" width="32%" alt="Agents and MCP settings">
  <br>
  <img src="docs/images/history-dark.png" width="32%" alt="History">
  <img src="docs/images/environments-dark.png" width="32%" alt="Environments">
  <img src="docs/images/streams-mock-dark.png" width="32%" alt="Streams and mock server">
</p>

---

## ✨ Highlights

- ⚡ **HTTP Workbench** — HTTP/1.1, HTTP/2, and HTTP/3 (`QUIC`), including the `QUERY` method, safe automatic retries in the collection runner, timing waterfall, wire audit, jq response filter, cookie jar, and code generation (cURL, fetch, axios, Go, C#, Python, Rust).

- 🔐 **Secrets & Auth** — Bearer, Basic, API Key, Digest, OAuth 2.0 (Client Credentials & PKCE), and AWS SigV4. Secrets live in your OS keychain (never plain-text SQLite), with live resolution for **HashiCorp Vault**, **1Password CLI**, and **AWS Secrets Manager**.

- 🧪 **Scripting, Visual Test Builder & Faker** — Sandboxed JS runtime with `Tapa.*` APIs, Vitest/Chai-style `Tapa.expect` (including `.soft` and `.poll`), Postman `pm.*` compatibility, one-click **Generate from response**, English + Persian/Iran Faker (`{{$faker.*}}`), and a headless CLI with JUnit XML output.

- 📡 **Realtime, RPC & Local Tools** — GraphQL, WebSocket, SSE, Socket.IO v4, MQTT 5.0, gRPC (`v1` reflection or `.proto`), SOAP/WSDL, built-in local **Mock Server**, **HTTP Capture Proxy** (with automatic secret scrubbing), and **Load Testing** (`p50`/`p95`/`p99`).

- 🌐 **Full Proxy Support** — `system` (env + OS settings), `none`, or `custom` with bypass lists across HTTP, WebSocket, SSE, Socket.IO, MQTT 5.0, and gRPC.

- 🔄 **Import, Export & Sync** — cURL, Postman v2.1 (with scripts), Insomnia v4, Bruno, HAR, OpenAPI 3.0–3.2 (with response schemas), WSDL, `.tapa` archives, and `.env` (secrets off by default). Store locally in **SQLite** or connect **PostgreSQL**. Optional **BYOB E2EE sync** (AES-256-GCM).

- 🗂️ **Isolated Workspaces** — Every workspace gets its own SQLite database, keychain scope, and accent bar so switching never mixes data.

- 🤖 **Agent & MCP Ready** — Let Claude, Cursor or VS Code work with your collections. Two ways to connect: the **built-in HTTP MCP server** (only TAPA needed, while it is open) or **`tapa-cli mcp`** (works with TAPA closed). Granular scopes, audit log, secret masking, and a live kill switch. [How to connect](#-use-tapa-with-an-ai-agent-mcp).

- 🎨 **Keyboard-First & Themeable** — Dark (default), light, and system themes, accent presets, command palette (`Ctrl+K`), quick request jumper (`Ctrl+P`), and self-hosted fonts (`Plus Jakarta Sans`, `JetBrains Mono`, `Vazirmatn`).


---

## 📥 Download & install

Get the file for your system from the [latest release](https://github.com/Amir-Zouerami/TAPA/releases/latest). Every file name says its OS and CPU, and `SHA256SUMS.txt` lets you verify your download.

| System | File | Install |
| --- | --- | --- |
| Windows 10/11 (64-bit) | `tapa_<version>_windows_amd64_setup.exe` | Run the installer (or use the `_portable.exe`, no install needed) |
| Linux, any distro | `tapa_<version>_linux_amd64.AppImage` | `chmod +x` the file, then run it |
| Debian / Ubuntu | `tapa_<version>_linux_amd64.deb` | `sudo apt install ./tapa_<version>_linux_amd64.deb` |
| Fedora / RHEL / openSUSE | `tapa_<version>_linux_amd64.rpm` | `sudo dnf install ./tapa_<version>_linux_amd64.rpm` |
| Arch / Manjaro | `tapa_<version>_linux_amd64.pkg.tar.zst` | `sudo pacman -U ./tapa_<version>_linux_amd64.pkg.tar.zst` |
| Linux, bare binary (**fastest start**) | `tapa_<version>_linux_amd64` | `chmod +x` the file, then run it. Needs GTK 4 and WebKitGTK 6 installed |
| macOS | `tapa_<version>_macos_<arch>.zip` | Unzip, then see the note below |
| Command line and agents (optional) | `tapa-cli_<version>_linux_amd64`, `tapa-cli_<version>_windows_amd64.exe`, `tapa-cli_<version>_macos_<arch>` | The `.deb`, `.rpm`, Arch package and Windows installer already include `tapa-cli`. Download it separately only for the AppImage, the bare binary or the portable `.exe` |

> **Fastest option on Linux:** the bare binary (`tapa_<version>_linux_amd64`) starts the quickest. The AppImage bundles its own libraries inside a compressed image that has to be mounted on every launch, so it boots more slowly. Use the AppImage when you want one file that runs on any distro without installing GTK and WebKitGTK yourself.

### ⚠️ Why Windows and macOS warn you

TAPA's builds are **not code-signed**. Code signing means paying a certificate authority (Windows) or Apple (macOS) a yearly fee so the operating system trusts the app on first launch. Microsoft and Apple both make this a paid gate: an open-source developer has to hand over money every year just to let people run their own free software without scary warnings. I refuse to pay for that, so TAPA ships unsigned and you run a couple of steps by hand. The code is open and the builds come straight from this repository's CI, so you can read and rebuild all of it yourself.

**Windows (SmartScreen):** when you see "Windows protected your PC", click **More info**, then **Run anyway**.

**macOS (Gatekeeper):** if macOS says the app "is damaged" or "can't be opened", clear the quarantine flag once, then open it normally:

```bash
xattr -dr com.apple.quarantine /Applications/TAPA.app
```

(Adjust the path if you put the app somewhere else. You can also right-click the app, choose **Open**, then confirm.)

**Verify your download** (optional): compare the checksum with `SHA256SUMS.txt`, for example `sha256sum -c SHA256SUMS.txt --ignore-missing` on Linux or `Get-FileHash <file>` in PowerShell.

---

## 🤖 Use TAPA with an AI agent (MCP)

**What it is.** MCP (Model Context Protocol) is the standard way for an AI assistant such as Claude, Cursor or VS Code to use another program. The assistant connects to TAPA, asks what it can do, and then calls those tools: list your collections, read a request, send it, run a collection, read the response. TAPA decides what the assistant is allowed to do, and you can change that at any time.

### What agents are allowed to do

All of it is controlled in **Settings > Agents (MCP)**, and every change takes effect immediately:

| Setting | Default | What it allows |
| --- | --- | --- |
| **Enable MCP server** (master switch) | On | Off blocks every agent call at once and disconnects connected assistants |
| Allow agents to **read** | On | Collections, requests, environments (secrets hidden), history, the guide |
| Allow agents to **edit** | **Off** | Create, change and delete requests, collections, folders, examples, environments and variables |
| Allow agents to **send requests** | **Off** | Send requests and run collections (this talks to real servers) |
| Never reveal **secret values** | On | An agent can use a secret in a request without ever seeing it |
| **Loopback HTTP server** | **Off** | The built-in server described below |

Secrets are masked for agents, the response bodies they get are scrubbed of credentials, and every call is written to an **audit log** in the same Settings page, together with the list of connected assistants.

### Two ways to connect

Both give the assistant the **same tools and the same permissions**. Pick the one that fits:

| | **A. Built-in HTTP server** | **B. `tapa-cli`** |
| --- | --- | --- |
| What it is | A server inside the TAPA app | A small command-line program the assistant starts itself (`tapa-cli mcp`) |
| What you need | Only the TAPA app, **open** | The app **and** the `tapa-cli` file |
| TAPA closed | Not available | Works, it opens your workspace itself |
| TAPA open | Works | Works, and changes appear in the TAPA window at once |
| Off by default? | **Yes**, you switch it on in Settings | No, but agents can only read until you allow more |
| Good for | Claude Code, Cursor, VS Code | Claude Desktop, and any assistant that starts a command |

**Why are there two programs?** `tapa` is the desktop app, with the window. `tapa-cli` is a small companion without a window. It is what assistants start for option B, and you can also use it yourself in a terminal or in CI: `tapa-cli send` sends a request, `tapa-cli run "My Collection" --junit report.xml` runs a collection. Both read the same workspace.

### Which download has what

| You installed | HTTP server (A) | `tapa-cli` (B) |
| --- | --- | --- |
| Debian / Ubuntu `.deb` | Yes | **Included**, at `/usr/local/bin/tapa-cli` |
| Fedora / openSUSE `.rpm` | Yes | **Included**, at `/usr/local/bin/tapa-cli` |
| Arch / Manjaro package | Yes | **Included**, at `/usr/local/bin/tapa-cli` |
| Windows installer (`_setup.exe`) | Yes | **Included**, in the install folder next to `tapa.exe` |
| Linux AppImage | Yes | Not included. Download it, or use A |
| Linux bare binary | Yes | Not included. Download it, or use A |
| Windows portable `.exe` | Yes | Not included. Download it, or use A |
| macOS | Yes | Not in the zip. Download `tapa-cli_<version>_macos_<arch>` from the release page, or use A. Like the app it is unsigned: run `xattr -d com.apple.quarantine tapa-cli` once |

The HTTP server is part of the app, so **every** build has it. `tapa-cli` is a separate file: where it is not included you can download `tapa-cli_<version>_linux_amd64` or `tapa-cli_<version>_windows_amd64.exe` from the [release page](https://github.com/Amir-Zouerami/TAPA/releases/latest).

### Set up option A: the built-in HTTP server

1. Open **Settings > Agents (MCP)** in TAPA.
2. Turn on **Loopback HTTP MCP server**. TAPA creates a token for you. Press **Save**: the server starts when you save.
3. Under **Connect an MCP client**, choose **App (HTTP)**, pick your assistant and press **Copy**. The snippet already contains your port and token.
4. Paste it into your assistant's MCP settings. For Claude Code the snippet is one command:

```sh
claude mcp add --transport http tapa http://127.0.0.1:18741/mcp \
  --header "Authorization: Bearer <your token>"
```

TAPA must be open while the assistant uses it. The server listens on `127.0.0.1` only, which means **this computer and nothing else**: it cannot be reached from your network or the internet, and every request needs the token. If the port is used by another program, Settings shows a red message and you can pick another port there.

### Set up option B: `tapa-cli`

1. Make sure `tapa-cli` is installed (see the table above).
2. In **Settings > Agents (MCP)** choose the **tapa-cli** tab, pick your assistant and press **Copy**.
3. Paste it into your assistant's MCP settings. For Claude Desktop, Cursor and VS Code that is a few lines of JSON, for Claude Code:

```sh
claude mcp add tapa -- tapa-cli mcp --client claude-code
```

If `tapa-cli` is not on your `PATH` (for example on Windows, where the installer puts it in its own folder), use its full path as the command, for example `C:\\Program Files\\Amir Zouerami\\TAPA\\tapa-cli.exe` in JSON (the installer's default folder is `C:\Program Files\Amir Zouerami\TAPA`).

### Check that it works

Ask your assistant something like "list my TAPA collections". Then look at **Settings > Agents (MCP)**: the assistant appears under connected clients and the call shows in the audit log. Use **Disconnect all agents** or the master switch to cut access immediately.

More details (every tool, permission rules, exit codes for scripts): [docs/AGENTS.md](docs/AGENTS.md).

---

## 📚 Documentation

Detailed guides with screenshots for every feature live in [`docs/`](docs/):

| Guide | What's inside |
| --- | --- |
| 🚀 **[Getting Started](docs/getting-started.md)** | Prerequisites, building from source, first-run tour, workspaces, keyboard shortcuts |
| 🌐 **[HTTP Workbench](docs/http-and-workbench.md)** | HTTP/1.1–3, `QUERY`, auth schemes, response inspector, jq filter, code generation, history |
| 🧪 **[Scripting & Testing](docs/scripting-and-testing.md)** | Visual test builder, `Tapa.*` API, `expect.soft` / `poll`, Faker, Postman `pm.*` compatibility, CLI & JUnit |
| 🔐 **[Environments & Secrets](docs/environments-and-secrets.md)** | Variable scopes, OS keychain, `.env` import/export, Vault / 1Password / AWS Secrets Manager |
| 📡 **[Protocols, Proxy & Tools](docs/protocols-and-tools.md)** | WebSocket, SSE, Socket.IO, MQTT 5, gRPC, GraphQL, proxy modes, mock server, capture proxy, load tests |
| 🔄 **[Import, Export & Sync](docs/import-export-and-sync.md)** | Supported formats, OpenAPI response schemas, SQLite/PostgreSQL, BYOB E2EE sync |
| 🤖 **[Agents & MCP](docs/AGENTS.md)** | Permission scopes, live kill switch, audit log, `tapa-cli`, stdio & HTTP MCP setup |


---

## 🚀 Quick Start

```sh
# Build the frontend and Go binaries
cd frontend && npm install && npm run build
cd ..
go build -o bin/TAPA .
go build -o bin/tapa-cli ./cmd/tapa

# Launch the desktop app
./bin/TAPA
```

### Headless CLI

```sh
# Send a request from the terminal
./bin/tapa-cli send GET https://httpbin.org/get --json

# Run a collection and emit a JUnit report for CI
./bin/tapa-cli run "Orders API" --env "Staging" --junit report.xml
```

`tapa-cli` is the command-line companion to the desktop app (`tapa`). The same build also starts the MCP server for AI agents, see [Connect an AI agent](#-use-tapa-with-an-ai-agent-mcp).

---

## 🛠️ Development & Verification

```sh
# Dev mode with hot reload
wails3 dev

# Regenerate TypeScript bindings after changing Go service methods
wails3 generate bindings -ts -d frontend/bindings

# Backend checks
go vet ./internal/... ./cmd/...
go test -race -count=1 ./internal/... ./cmd/...

# Frontend checks
cd frontend
npx tsc --noEmit && npm run lint && npm run knip && npx vitest run && npm run build
```

Architecture decisions and product notes are kept in [`docs/DECISIONS.md`](docs/DECISIONS.md), [`docs/SPEC.md`](docs/SPEC.md), and [`docs/TODO.md`](docs/TODO.md).

## 💾 Your data, backup and restore

Everything lives in one folder on your machine; nothing is uploaded.

| OS | Data folder |
| --- | --- |
| Linux | `~/.config/TAPA/` (`$XDG_CONFIG_HOME/TAPA` if set) |
| macOS | `~/Library/Application Support/TAPA/` |
| Windows | `%LocalAppData%\TAPA\` (`C:\Users\<you>\AppData\Local\TAPA`) |

- `tapa.sqlite` (+ `-wal` / `-shm` while running): collections, requests, environments, history (with each response), settings, saved load-test reports.
- `workspaces.json` and `workspaces/`: your other workspaces, one database each.
- `backups/`: snapshots from **Backup Database** (OpenAPI & Sync page); the newest 5 are kept.
- `secrets.enc` / `secrets.key`: only present when the OS keychain was unavailable.

**Back up:** click *Backup Database*, or quit TAPA and copy the whole folder.
**Restore / move machines:** quit TAPA, put the folder back at the path above (or copy a backup file over `tapa.sqlite` after deleting `tapa.sqlite-wal` and `tapa.sqlite-shm`), start TAPA.
**Secrets** are kept in the OS keychain (service `tapa-api-client`), not in the database, so on a new computer they must be entered again.

## License

Licensed under the [Apache License 2.0](LICENSE). Redistributions must retain the attribution in [`NOTICE`](NOTICE).

## End-to-end tests

The e2e suite drives the real Go backend in headless Chromium. Install a browser once with `npx playwright install chromium`, or point `TAPA_E2E_CHROME` at an existing Chrome/Chromium binary, then run `npm run e2e` in `frontend/`.
