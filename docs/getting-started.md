# Getting Started

TAPA is a fast, local-first desktop API client built with Go ([Wails v3](https://v3.wails.io/)) and React. Everything stays on your machine by default—no mandatory account or cloud workspace.

![TAPA Workbench in Dark Mode](images/workbench-dark.png)

## Install & Run from Source

### Prerequisites

- **Go** `1.27.5` or later
- **Node.js** `20+` and `npm`
- **Linux:** GTK 4 and WebKitGTK development libraries (required by Wails v3)
- **Wails v3 CLI** (`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`) — only needed for dev hot-reload or regenerating TypeScript bindings

### Build the Desktop App & CLI

```sh
cd frontend && npm install && npm run build
cd ..
go build -o bin/TAPA .
go build -o bin/tapa-cli ./cmd/tapa
```

Launch the desktop app:

```sh
./bin/TAPA
```

### Run in Dev Mode

```sh
wails3 dev
```

## First Launch & Tour

On first launch, TAPA greets you with a short welcome screen and an interactive tour highlighting:

1. **Collections & Sidebar** — organize requests into folders and workspaces.
2. **Command Palette (`Ctrl+K`)** — jump to any request, run actions, or switch settings without touching the mouse.
3. **Quick Request Filter (`Ctrl+P`)** — jump between endpoints immediately; press again to return to your previous view.
4. **Theme Toggle** — dark mode is the default, with light and system modes available in Settings or the top bar.

You can replay the welcome tour anytime from the **Help** menu.

## Workspaces

Each workspace is completely isolated with its own SQLite database and OS keychain scope. Switch workspaces or create new ones from the workspace selector in the top-left of the sidebar.

- Each workspace gets its own accent color in the status bar so you always know where you are working.
- Deleting a workspace removes both its local folder and its scoped keychain entries.

## Your data, backup and restore

Everything lives in one folder on your machine; nothing is uploaded.

| OS | Data folder |
| --- | --- |
| Linux | `~/.config/TAPA/` (`$XDG_CONFIG_HOME/TAPA` if set) |
| macOS | `~/Library/Application Support/TAPA/` |
| Windows | `%LocalAppData%\TAPA\` (`C:\Users\<you>\AppData\Local\TAPA`) |

- `tapa.sqlite` (+ `-wal` / `-shm` while running): collections, requests, environments, history (with each response), settings, saved load-test reports.
- `workspaces.json` and `workspaces/`: your other workspaces, one database each.
- `backups/`: snapshots from **Backup Database** (OpenAPI & Sync page); the newest 10 are kept.
- `secrets.enc` / `secrets.key`: only present when the OS keychain was unavailable.

**Back up:** click *Backup Database*, or quit TAPA and copy the whole folder.
**Restore / move machines:** quit TAPA, put the folder back at the path above (or copy a backup file over `tapa.sqlite` after deleting `tapa.sqlite-wal` and `tapa.sqlite-shm`), start TAPA.
**Secrets** are kept in the OS keychain (service `tapa-api-client`), not in the database, so on a new computer they must be entered again.

## Keyboard Shortcuts

TAPA suppresses conflicting browser/webview defaults so desktop shortcuts feel native:

| Shortcut | Action |
| --- | --- |
| `Ctrl+Enter` | Send the active request |
| `Ctrl+K` | Open Command Palette |
| `Ctrl+P` | Quick filter / jump to request (press twice to go back) |
| `Ctrl+B` | Toggle sidebar |
| `Ctrl+,` | Open Settings |
| `Ctrl+W` | Close active request tab |
| `Ctrl+Shift+T` | Reopen last closed tab |

![Settings — Appearance](images/settings-appearance-dark.png)

Customize shortcuts, theme (`dark` / `light` / `system`), accent preset, UI/editor font sizes, and history limits under **Settings**.
