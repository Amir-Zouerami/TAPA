# Protocols, Proxy & Local Tools

Beyond standard HTTP, TAPA ships built-in clients and local developer tools under **Streams & Mock**.

![Streams and Mock](images/streams-mock-dark.png)

## Realtime & RPC Protocols

- **WebSocket (`ws://` / `wss://`):** Subprotocols, custom headers, binary frame display (base64 + size), incremental event log.
- **Server-Sent Events (SSE):** Custom headers, HTTP method/body support, automatic reconnect with `Last-Event-ID`.
- **Socket.IO v4:** Namespace selector, JSON connect auth payload, named event emitter.
- **MQTT 5.0 (`mqtt://`, `mqtts://`, `ws://`, `wss://`):** QoS 0/1/2 subscribe & publish, retain flag, automatic reconnect and resubscription.
- **gRPC:** Unary invocation via live server reflection (`v1`) or pasted `.proto` definitions, metadata headers, TLS/mTLS options.
- **GraphQL:** Schema introspection (`__schema`), query/mutation/subscription exploration, typed variable editor.
- **SOAP / WSDL:** Import `.wsdl` files directly into request collections.

## Proxy Settings

Configure outbound proxy behavior in **Settings → Requests**:

- **`system` (default):** Follows `HTTP_PROXY`, `HTTPS_PROXY`, `ALL_PROXY`, `NO_PROXY`, then OS proxy settings on Windows and macOS.
- **`none`:** Connects directly, bypassing environment and OS proxies.
- **`custom`:** Specify a proxy URL (`http`, `https`, `socks5`, `socks5h`) plus a bypass list.

Proxy settings apply to:

- HTTP requests (per-request proxy override always wins)
- WebSocket, SSE, and Socket.IO
- MQTT 5.0 (both WebSocket and raw TCP/TLS `CONNECT` / SOCKS5 tunnels)
- gRPC (per-dial resolution via `WithContextDialer`)

The **Network / Wire Audit** tab shows the exact proxy used for each HTTP request with credentials redacted.

## Local Mock Server

Start an in-process HTTP mock server bound to `127.0.0.1` backed by your saved request examples. Any request you save with example responses becomes a live route instantly, with hit logging and optional CORS control.

## HTTP Capture Proxy

Run a local forward capture proxy on `127.0.0.1` to record live CLI, backend, or browser traffic:

- Built-in loop detection and DNS-rebinding/SSRF protection (refuses non-absolute URIs).
- Bounded body capture in memory.
- Selecting entries to import into a collection **automatically scrubs live credentials** before saving.

## Load Testing

Run concurrent virtual-user load tests against any request using your resolved variable scopes. Reports total throughput, error rate, and `p50` / `p95` / `p99` latency percentiles. Cancel running tests at any time.
