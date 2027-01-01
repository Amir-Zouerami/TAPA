import { Kbd } from '@/shared/ui/Kbd';
import type { Keybinding } from '@/shared/types/domain';
import {
  formatChord,
  resolveChord,
  COMMAND_REGISTRY,
} from '@/shared/lib/keybindings';

export interface GuideSection {
  id: string;
  title: string;
  summary: string;
  keywords: string;
  content: React.ReactNode;
}

/** Builds the core workflow, HTTP methods, environments, streams, sync, shortcuts, and agents guide sections. */
export function buildCoreGuideSections(
  bindings: readonly Keybinding[] | undefined,
): {
  intro: GuideSection[];
  reference: GuideSection[];
} {
  const intro: GuideSection[] = [
    {
      id: 'getting-started',
      title: 'Getting started',
      summary: 'Your APIs, stored locally with zero bloat.',
      keywords: 'start intro overview welcome quickstart',
      content: (
        <>
          <p className="text-[14px] leading-relaxed text-muted">
            TAPA stores collections, environments, and bounded execution history
            locally on your machine using SQLite by default (or optional
            PostgreSQL). Secrets live in your OS keychain rather than plain-text
            database rows.
          </p>
          <h2 className="mt-7 text-[18px] font-extrabold tracking-tight text-ink">
            Core workflow
          </h2>
          <ol className="mt-2 list-decimal space-y-1.5 pl-5 text-[14px] leading-relaxed text-muted">
            <li>
              Create or select a request in the sidebar tree, or press{' '}
              <Kbd>Ctrl N</Kbd> for a blank tab.
            </li>
            <li>
              Pick an HTTP method and type your URL. Wrap reusable values in{' '}
              <code className="rounded bg-sunken px-1.5 py-0.5 text-[12.5px] text-ink">
                {'{{base_url}}'}
              </code>
              .
            </li>
            <li>
              Press <Kbd>Ctrl ↵</Kbd> to send. Your active response tab stays
              selected so you never lose your place.
            </li>
            <li>
              Open the Command Palette anytime with <Kbd>Ctrl P</Kbd> or{' '}
              <Kbd>Ctrl K</Kbd>.
            </li>
          </ol>
        </>
      ),
    },
    {
      id: 'requests',
      title: 'Requests & methods',
      summary: 'Tabs, HTTP/1.1–3, auth, bodies, and the QUERY method.',
      keywords: 'http get post put patch delete query rfc 10008 tabs url body',
      content: (
        <>
          <p className="text-[14px] leading-relaxed text-muted">
            Requests run in the Go transport engine with HTTP/1.1, HTTP/2, and
            HTTP/3 support, automatic decompression (gzip, br, zstd), redirects,
            mTLS certificates, and detailed timing waterfalls.
          </p>
          <p className="mt-3 text-[14px] leading-relaxed text-muted">
            Copied a cURL command? Press <Kbd>Ctrl V</Kbd> on the workbench and
            it opens in a new tab. Pasting it into the URL bar fills the current
            request instead.
          </p>
          <h2 className="mt-7 text-[18px] font-extrabold tracking-tight text-ink">
            Supported HTTP methods
          </h2>
          <table className="mt-3 w-full border-collapse text-[13px]">
            <thead>
              <tr className="border-b border-line text-left text-[10.5px] font-bold tracking-[0.07em] text-muted uppercase">
                <th className="py-2 pr-4">Method</th>
                <th className="py-2">Use</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-line">
              <tr>
                <td className="py-2.5 pr-4 font-mono font-bold text-method-get">
                  GET
                </td>
                <td className="py-2.5 text-muted">
                  Safe, idempotent resource retrieval.
                </td>
              </tr>
              <tr>
                <td className="py-2.5 pr-4 font-mono font-bold text-method-query">
                  QUERY
                </td>
                <td className="py-2.5 text-muted">
                  Standardized (RFC 10008) safe, idempotent method with a
                  request body — ideal for complex searches that do not fit in a
                  URL. TAPA sends the body, keeps the method on redirects and
                  warns when a server answers 405 or 501.
                </td>
              </tr>
              <tr>
                <td className="py-2.5 pr-4 font-mono font-bold text-method-post">
                  POST
                </td>
                <td className="py-2.5 text-muted">
                  Create resources or submit payloads.
                </td>
              </tr>
              <tr>
                <td className="py-2.5 pr-4 font-mono font-bold text-method-put">
                  PUT / PATCH
                </td>
                <td className="py-2.5 text-muted">
                  Replace or partially update a resource.
                </td>
              </tr>
              <tr>
                <td className="py-2.5 pr-4 font-mono font-bold text-method-delete">
                  DELETE
                </td>
                <td className="py-2.5 text-muted">Remove a resource.</td>
              </tr>
            </tbody>
          </table>
          <h2 className="mt-7 text-[18px] font-extrabold tracking-tight text-ink">
            Tab shortcuts
          </h2>
          <p className="mt-2 text-[14px] leading-relaxed text-muted">
            Switch tabs with <Kbd>Ctrl Tab</Kbd> / <Kbd>Ctrl Shift Tab</Kbd> or{' '}
            <Kbd>Alt 1..9</Kbd>. Close with <Kbd>Ctrl W</Kbd> and reopen the
            last closed tab (including unsaved edits) with{' '}
            <Kbd>Ctrl Shift T</Kbd>.
          </p>
        </>
      ),
    },
    {
      id: 'environments',
      title: 'Variables & environments',
      summary: 'Scopes, OS keychain secrets, and safe export.',
      keywords: 'env secrets keychain export global variable',
      content: (
        <>
          <p className="text-[14px] leading-relaxed text-muted">
            Reference variables with{' '}
            <code className="rounded bg-sunken px-1.5 py-0.5 text-[12.5px] text-ink">
              {'{{name}}'}
            </code>{' '}
            inside URLs, query params, headers, auth fields, and bodies. Secret
            variables are stored in the OS keychain and masked in exports by
            default.
          </p>
          <h2 className="mt-7 text-[18px] font-extrabold tracking-tight text-ink">
            Quick switching
          </h2>
          <p className="mt-2 text-[14px] leading-relaxed text-muted">
            Switch environments from the top bar menu or with{' '}
            <Kbd>Ctrl Alt 1..9</Kbd>. Open the Environments manager with{' '}
            <Kbd>Ctrl 3</Kbd> or <Kbd>Ctrl Shift E</Kbd>.
          </p>
        </>
      ),
    },
  ];

  const reference: GuideSection[] = [
    {
      id: 'streams',
      title: 'Streams, Mock & Load',
      summary: 'Realtime clients, capture proxy, mock server, and load tests.',
      keywords: 'websocket sse mqtt socketio grpc mock proxy load stress',
      content: (
        <p className="text-[14px] leading-relaxed text-muted">
          Open <strong className="text-ink">Streams &amp; Mock</strong> with{' '}
          <Kbd>Ctrl 2</Kbd> to work with WebSocket, Server-Sent Events,
          Socket.IO, MQTT 5.0, gRPC (reflection or{' '}
          <code className="rounded bg-sunken px-1.5 py-0.5 text-[12.5px] text-ink">
            .proto
          </code>
          ), a local Mock Server, an HTTP Capture Proxy, and a multi-VU Load
          Tester.
        </p>
      ),
    },
    {
      id: 'sync',
      title: 'Import, export & sync',
      summary: 'OpenAPI, Postman, cURL, Bruno, HAR, BYOB, and Schematica.',
      keywords: 'openapi swagger postman curl bruno har byob sync schematica',
      content: (
        <p className="text-[14px] leading-relaxed text-muted">
          Visit <strong className="text-ink">OpenAPI &amp; Sync</strong> (
          <Kbd>Ctrl 5</Kbd>) to import specs or cURL / Postman / Bruno / HAR
          collections, connect a Bring-Your-Own-Backend sync server with
          optional AES-256-GCM encryption, or link a Schematica instance. To
          export one collection as OpenAPI or Postman, pick it in{' '}
          <strong className="text-ink">Export a collection</strong> and press
          Copy export.
        </p>
      ),
    },
    {
      id: 'data',
      title: 'Where your data lives',
      summary: 'Data folder per OS, backup, restore and secrets.',
      keywords:
        'data folder location path backup restore sqlite database migrate move machine keychain secrets appdata config',
      content: (
        <>
          <p className="text-[14px] leading-relaxed text-muted">
            Everything TAPA stores is in one folder on your machine. Nothing is
            sent anywhere.
          </p>
          <div className="mt-3 overflow-hidden rounded-lg border border-line text-[13px]">
            {[
              ['Linux', '~/.config/TAPA/  ($XDG_CONFIG_HOME/TAPA if set)'],
              ['macOS', '~/Library/Application Support/TAPA/'],
              [
                'Windows',
                '%LocalAppData%\\TAPA\\  (C:\\Users\\you\\AppData\\Local\\TAPA)',
              ],
            ].map(([os, path]) => (
              <div
                key={os}
                className="flex gap-3 border-b border-line px-3 py-2 last:border-b-0"
              >
                <span className="w-20 shrink-0 font-semibold text-ink">
                  {os}
                </span>
                <code className="text-[12.5px] break-all text-muted">
                  {path}
                </code>
              </div>
            ))}
          </div>
          <h2 className="mt-7 text-[18px] font-extrabold tracking-tight text-ink">
            What is in it
          </h2>
          <ul className="mt-2 list-disc space-y-1.5 pl-5 text-[14px] leading-relaxed text-muted">
            <li>
              <code className="text-ink">tapa.sqlite</code> (plus{' '}
              <code className="text-ink">-wal</code> and{' '}
              <code className="text-ink">-shm</code> files while TAPA runs):
              collections, requests, environments, history, settings and saved
              load-test reports.
            </li>
            <li>
              <code className="text-ink">workspaces.json</code> and{' '}
              <code className="text-ink">workspaces/</code>: your other
              workspaces, each with its own database.
            </li>
            <li>
              <code className="text-ink">backups/</code>: copies made by{' '}
              <strong className="text-ink">Backup Database</strong> (OpenAPI
              &amp; Sync page). The newest 5 are kept.
            </li>
            <li>
              <code className="text-ink">secrets.enc</code> and{' '}
              <code className="text-ink">secrets.key</code>: only present when
              your OS keychain was unavailable.
            </li>
          </ul>
          <h2 className="mt-7 text-[18px] font-extrabold tracking-tight text-ink">
            Back up
          </h2>
          <p className="mt-2 text-[14px] leading-relaxed text-muted">
            Click <strong className="text-ink">Backup Database</strong> for a
            consistent snapshot in <code className="text-ink">backups/</code>,
            or close TAPA and copy the whole folder above. Copy the folder, not
            just <code className="text-ink">tapa.sqlite</code>, if TAPA is still
            running.
          </p>
          <h2 className="mt-7 text-[18px] font-extrabold tracking-tight text-ink">
            Restore, or move to another computer
          </h2>
          <ol className="mt-2 list-decimal space-y-1.5 pl-5 text-[14px] leading-relaxed text-muted">
            <li>Quit TAPA completely.</li>
            <li>
              Restore a whole folder copy by putting it back at the path above.
              To restore one backup file, delete{' '}
              <code className="text-ink">tapa.sqlite-wal</code> and{' '}
              <code className="text-ink">tapa.sqlite-shm</code>, then copy the
              backup over <code className="text-ink">tapa.sqlite</code>{' '}
              (renamed).
            </li>
            <li>Start TAPA.</li>
          </ol>
          <h2 className="mt-7 text-[18px] font-extrabold tracking-tight text-ink">
            Secrets
          </h2>
          <p className="mt-2 text-[14px] leading-relaxed text-muted">
            Secret variables and credentials live in your OS keychain (Secret
            Service on Linux, Keychain on macOS, Credential Manager on Windows),
            under the name <code className="text-ink">tapa-api-client</code>,
            not in the database. A restored database on a new computer therefore
            needs those secrets entered again.
          </p>
        </>
      ),
    },
    {
      id: 'shortcuts',
      title: 'Keyboard shortcuts',
      summary: 'VS Code style shortcuts across the entire app.',
      keywords: 'keys hotkeys bindings keyboard ctrl alt f1',
      content: (
        <table className="mt-2 w-full border-collapse text-[13px]">
          <thead>
            <tr className="border-b border-line text-left text-[10.5px] font-bold tracking-[0.07em] text-muted uppercase">
              <th className="py-2 pr-4">Command</th>
              <th className="py-2 text-right">Shortcut</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-line">
            {COMMAND_REGISTRY.filter((c) => !c.hidden && c.defaultChord).map(
              (cmd) => (
                <tr key={cmd.id}>
                  <td className="py-2 pr-4 text-ink">{cmd.label}</td>
                  <td className="py-2 text-right">
                    <Kbd>{formatChord(resolveChord(cmd.id, bindings))}</Kbd>
                  </td>
                </tr>
              ),
            )}
          </tbody>
        </table>
      ),
    },
    {
      id: 'agents',
      title: 'Working with agents (MCP)',
      summary: 'Two ways to connect, scopes, kill switch, and scrubbing.',
      keywords: 'agent mcp cli http stdio scopes audit kill switch scrub',
      content: (
        <>
          <p className="text-[14px] leading-relaxed text-muted">
            An AI assistant can use TAPA through MCP, in two ways that share the
            same tools and permissions.{' '}
            <strong className="text-ink">App (HTTP)</strong> is a server built
            into this app on 127.0.0.1 with a bearer token; it needs only TAPA,
            open. <strong className="text-ink">tapa-cli</strong> is the
            command-line companion, started by the assistant with{' '}
            <code className="rounded bg-sunken px-1.5 py-0.5 font-mono text-[12.5px] text-ink">
              tapa-cli mcp
            </code>
            ; it also works while TAPA is closed. Pick one in{' '}
            <strong className="text-ink">Settings &rarr; Agents (MCP)</strong>{' '}
            and copy the snippet for your assistant. You can also run any
            command from a shell as{' '}
            <code className="rounded bg-sunken px-1.5 py-0.5 font-mono text-[12.5px] text-ink">
              tapa-cli &lt;command&gt; --json
            </code>
            .
          </p>
          <p className="mt-3 text-[14px] leading-relaxed text-muted">
            Access is <strong className="text-ink">read-only by default</strong>{' '}
            and policy is checked live on every call, so turning off the kill
            switch or a scope in{' '}
            <strong className="text-ink">Settings &rarr; Agents (MCP)</strong>{' '}
            takes effect immediately.
          </p>
          <p className="mt-3 text-[14px] leading-relaxed text-muted">
            Secrets are masked in environments, and response bodies, headers,
            logs, assertion values, and unified diffs are scrubbed before
            leaving the process. The plain{' '}
            <code className="font-mono text-ink">send</code>,{' '}
            <code className="font-mono text-ink">run</code> and{' '}
            <code className="font-mono text-ink">collections</code> commands are
            yours: they are not subject to agent policy and print raw output.
          </p>
          <pre className="mt-4 overflow-x-auto rounded-[10px] bg-sunken p-4 font-mono text-[12.5px] leading-relaxed text-ink">
            {`tapa-cli collections_list --json
tapa-cli requests_get --args '{"id":"req-123"}' --json
tapa-cli mcp --client my-assistant`}
          </pre>
        </>
      ),
    },
  ];

  return { intro, reference };
}
