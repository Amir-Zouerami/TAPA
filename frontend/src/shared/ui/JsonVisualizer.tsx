import { useState } from 'react';

/**
 * Renders a user template inside `public/visualizer.html`, a sandboxed opaque-origin document with
 * its own CSP. The template is handed over with postMessage once the frame loads; the frame is
 * remounted per template so the one-shot listener inside it is always fresh.
 */
function VisualizerFrame({ doc }: { doc: string }) {
  return (
    <iframe
      key={doc}
      title="Response Visualizer Sandbox"
      sandbox="allow-scripts"
      src="/visualizer.html"
      onLoad={(e) => {
        e.currentTarget.contentWindow?.postMessage(doc, '*');
      }}
      className="h-64 w-full rounded border border-line bg-canvas"
    />
  );
}

interface JsonVisualizerProps {
  rawJson: string;
}

function formatCell(val: unknown): string {
  if (val === null || val === undefined) return '—';
  if (typeof val === 'string') return val;
  if (typeof val === 'number' || typeof val === 'boolean') return String(val);
  return JSON.stringify(val);
}

const DEFAULT_TEMPLATE = `<style>
  body { font-family: system-ui, sans-serif; padding: 12px; color: #e5e7eb; background: #131417; }
  .card { border: 1px solid #2a2d35; border-radius: 8px; padding: 12px; margin-bottom: 8px; }
  pre { font-size: 12px; overflow: auto; }
</style>
<div class="card">
  <strong>Custom Sandboxed Template Preview</strong>
  <pre id="out"></pre>
</div>
<script>
  const data = {{json}};
  document.getElementById('out').textContent = JSON.stringify(data, null, 2);
</script>`;

/**
 * Response Visualizer rendering JSON arrays/objects into structured tables,
 * plus an optional sandboxed HTML/chart template sandbox (`allow-scripts` isolated origin).
 */
export function JsonVisualizer({ rawJson }: JsonVisualizerProps) {
  const [mode, setMode] = useState<'table' | 'template'>('table');
  const [templateHtml, setTemplateHtml] = useState(DEFAULT_TEMPLATE);

  let parsed: unknown;
  try {
    parsed = JSON.parse(rawJson);
  } catch {
    return (
      <div className="p-4 text-xs text-subtle">
        Visualizer requires valid JSON response data.
      </div>
    );
  }

  let rows: Array<Record<string, unknown>> = [];
  if (Array.isArray(parsed)) {
    rows = parsed.filter(
      (item): item is Record<string, unknown> =>
        typeof item === 'object' && item !== null && !Array.isArray(item),
    );
  } else if (typeof parsed === 'object' && parsed !== null) {
    const obj = parsed as Record<string, unknown>;
    const firstArray = Object.values(obj).find(
      (v): v is Array<Record<string, unknown>> =>
        Array.isArray(v) &&
        v.length > 0 &&
        typeof v[0] === 'object' &&
        v[0] !== null,
    );
    rows = firstArray ?? [obj];
  }

  const safeJsonLiteral = JSON.stringify(parsed).replaceAll('<', '\\u003c');
  const renderedDoc = templateHtml.replaceAll(
    '{{json}}',
    () => safeJsonLiteral,
  );

  const columns = Array.from(
    new Set(rows.slice(0, 50).flatMap((r) => Object.keys(r))),
  ).slice(0, 12);

  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-center gap-2 text-xs">
        <button
          type="button"
          onClick={() => {
            setMode('table');
          }}
          className={`rounded px-2.5 py-1 ${
            mode === 'table'
              ? 'bg-accent/15 font-semibold text-accent'
              : 'text-subtle hover:text-ink'
          }`}
        >
          Auto Table
        </button>
        <button
          type="button"
          onClick={() => {
            setMode('template');
          }}
          className={`rounded px-2.5 py-1 ${
            mode === 'template'
              ? 'bg-accent/15 font-semibold text-accent'
              : 'text-subtle hover:text-ink'
          }`}
        >
          HTML Template
        </button>
      </div>

      {mode === 'template' ? (
        <div className="flex flex-col gap-2">
          <textarea
            rows={5}
            value={templateHtml}
            onChange={(e) => {
              setTemplateHtml(e.target.value);
            }}
            className="w-full rounded border border-line bg-canvas p-2 font-mono text-[11px] text-ink outline-none"
          />
          <VisualizerFrame doc={renderedDoc} />
        </div>
      ) : rows.length === 0 ? (
        <div className="p-4 font-mono text-xs text-muted">
          {formatCell(parsed)}
        </div>
      ) : (
        <div className="overflow-auto rounded-md border border-line bg-surface">
          <table className="w-full border-collapse text-left text-xs">
            <thead>
              <tr className="border-b border-line bg-sunken/60 text-[11px] font-semibold text-subtle">
                {columns.map((col) => (
                  <th key={col} className="px-3 py-2 whitespace-nowrap">
                    {col}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody className="divide-y divide-line/60 font-mono">
              {rows.slice(0, 200).map((row, idx) => (
                <tr key={String(idx)} className="hover:bg-sunken/40">
                  {columns.map((col) => (
                    <td
                      key={col}
                      className="max-w-[240px] truncate px-3 py-1.5 text-ink"
                      title={formatCell(row[col])}
                    >
                      {formatCell(row[col])}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
