# HTTP Workbench

The workbench is designed around flat, high-contrast surfaces and fast keyboard navigation.

![TAPA Workbench in Light Mode](images/workbench-light.png)

## Supported Methods & Protocols

- **HTTP/1.1, HTTP/2, and HTTP/3** (QUIC) with connection pooling.
- **Standard methods:** `GET`, `POST`, `PUT`, `PATCH`, `DELETE`, `OPTIONS`, `HEAD`, and **`QUERY`** (safe & idempotent requests with bodies, including redirect preservation and 405/501 server notices).
- **Safe retries in the collection runner:** `GET`, `HEAD`, `OPTIONS`, and `QUERY` automatically retry once on transient network errors or `502`/`503`/`504` responses without duplicating pre-request scripts or history entries.

## Request Editor

- **Params & URL bar:** Paste a full URL or raw `cURL` command directly into the URL bar to auto-populate method, headers, and body. Press `Ctrl+V` (`Cmd+V` on macOS) anywhere else on the workbench page with a `cURL` command on the clipboard and it opens in a new tab.
- **Variables:** Type `{{variableName}}` anywhere in URLs, headers, or bodies. Hover any variable to preview its resolved value (secrets stay masked) and edit it inline.
- **Body modes:** JSON, XML, GraphQL, `form-data`, `x-www-form-urlencoded`, raw text, and binary file upload.
- **Auth inheritance:** Configure authentication at the collection, folder, or request level:
  - Bearer Token
  - Basic Auth
  - API Key (header or query)
  - HTTP Digest
  - OAuth 2.0 (Client Credentials & Authorization Code + PKCE on `127.0.0.1`)
  - AWS SigV4
- **Saving a new request:** `Ctrl+S` on a request that was never saved asks for a name, a collection and a folder (or **+ New folder…**, which asks for the folder's name). The pickers filter as you type, so a hundred collections or folders stay quick to search.
- **The sidebar:** each collection, folder and request has a **⋯** menu (rename, duplicate, add, run, delete) and a **+** button on hover. Double-click a name to rename it in place. Drag the edge of the sidebar to resize it (double-click the edge to reset).
- **Closing:** `Ctrl+W` closes the request tab; on Settings, the Guide and the other pages it closes the page and returns to the workbench.

## Response Inspector

Every response gives you:

- **Body view:** Syntax-highlighted JSON/XML/HTML/text powered by Lantern Shiki themes, interactive collapsible JSON tree view, HTML preview, and large-payload virtualization.
- **Headers & Cookies:** Searchable tables with automatic workspace cookie jar management.
- **Timing Waterfall:** DNS, TCP connect, TLS handshake, TTFB, and total duration breakdown.
- **Wire Audit:** Exact resolved URL, method, headers, body preview, and which proxy was actually used (with credentials redacted).
- **jq Filter:** Slice and transform JSON responses inline without leaving the app.
- **Save to File:** Uses the native OS Save dialog to export response bodies directly to disk.
- **Right-click menu:** on a response body, copy the selection, copy a JSON value or its path (tree view), **Set as environment variable…** (pick the environment and name; mark it secret if you like), copy the whole body, or save it to a file.
- **Examples:** **Save example** asks for a name and keeps the whole exchange as it was: status, headers, cookies, body, size and time, and the request that produced it. The request's credentials are hidden when it is stored.

## Code Generation

Generate copyable snippets for the active request with optional secret redaction:

- `cURL` (including `-X QUERY`)
- JavaScript `fetch` & `axios`
- Go (`net/http`)
- C# (`HttpClient`)
- Python (`requests`)
- Rust (`reqwest`)

## History

Every request execution is logged locally in a bounded history store (default 300 entries, configurable in Settings) with secrets scrubbed automatically. Each entry keeps the request as sent and the server's response (secrets scrubbed, body capped at 256 KiB). Filter, inspect, pin, or replay past requests from the **History** tab: replay opens a tab with the request and its stored response.

![Request History](images/history-dark.png)
