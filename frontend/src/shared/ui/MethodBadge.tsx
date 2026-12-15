const METHOD_COLOR_VAR: Partial<Record<string, string>> = {
  GET: 'var(--cl-method-get)',
  QUERY: 'var(--cl-method-query)',
  POST: 'var(--cl-method-post)',
  PUT: 'var(--cl-method-put)',
  PATCH: 'var(--cl-method-patch)',
  DELETE: 'var(--cl-method-delete)',
  OPTIONS: 'var(--cl-muted)',
  HEAD: 'var(--cl-muted)',
};

interface MethodBadgeProps {
  method: string;
  compact?: boolean;
}

/**
 * Flat Campfire Lantern 2.0 HTTP method label using semantic verb colours
 * (`--cl-method-*`) with no boxed pill chrome.
 */
export function MethodBadge({ method, compact = false }: MethodBadgeProps) {
  const upper = method.toUpperCase();
  const label = upper === 'DELETE' && compact ? 'DEL' : upper;
  const color = METHOD_COLOR_VAR[upper] ?? 'var(--cl-method-get)';

  return (
    <span
      style={{ color }}
      className={`inline-flex shrink-0 items-center font-mono font-extrabold tracking-[0.02em] ${
        compact ? 'min-w-[38px] text-[10.5px]' : 'min-w-[46px] text-[11px]'
      }`}
    >
      {label}
    </span>
  );
}
