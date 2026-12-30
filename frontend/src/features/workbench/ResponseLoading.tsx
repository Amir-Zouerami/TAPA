import { Filter, Search } from 'lucide-react';

import { chip } from '@/shared/ui/buttonStyles';
import { TappyMascot } from '@/shared/ui/TappyMascot';

import { focusRing, buttonSecondary } from './styles';
import { useInspectorTabUi, type BodyViewMode } from './inspectorUiStore';

const BODY_MODES: readonly BodyViewMode[] = [
  'pretty',
  'raw',
  'tree',
  'visual',
  'hex',
  'preview',
];

/**
 * The body area while a request is running: the same toolbar and jq bar as the real
 * thing, disabled (the filter text the user typed stays visible), with Tappy waiting below.
 */
export function ResponseBodyLoading({ tabId }: { tabId: string }) {
  const ui = useInspectorTabUi(tabId);

  return (
    <div className="flex min-h-0 flex-1 flex-col" aria-busy="true">
      <div className="flex items-center justify-end gap-1 border-b border-line px-3 py-1">
        <div className="flex gap-1">
          {BODY_MODES.map((mode) => (
            <button
              key={mode}
              type="button"
              disabled
              className={`${chip(ui.bodyMode === mode)} capitalize disabled:cursor-not-allowed disabled:opacity-45`}
            >
              {mode}
            </button>
          ))}
        </div>
        <button
          type="button"
          disabled
          className={`ml-1 ${buttonSecondary} disabled:cursor-not-allowed`}
        >
          Copy
        </button>
      </div>

      <div className="flex items-center gap-2 border-b border-line bg-canvas px-3 py-1.5 opacity-60">
        <Filter className="h-3.5 w-3.5 text-subtle" aria-hidden="true" />
        <input
          type="text"
          disabled
          readOnly
          value={ui.jqExpr}
          aria-label="jq filter expression"
          placeholder="jq filter (e.g. .items[0].name), press Enter"
          className={`flex-1 cursor-not-allowed rounded bg-transparent font-mono text-xs text-ink outline-none ${focusRing}`}
        />
        <button
          type="button"
          disabled
          className={`${buttonSecondary} disabled:cursor-not-allowed`}
        >
          <Search className="h-3 w-3" />
          Filter
        </button>
      </div>

      <TappyWaiting />
    </div>
  );
}

/** Tappy waiting for the response, for any other response section while a request runs. */
export function ResponsePanelLoading() {
  return <TappyWaiting />;
}

/** The mascot, thinking, while the request is in flight. */
function TappyWaiting() {
  return (
    <div
      role="status"
      aria-busy="true"
      aria-label="Waiting for the response"
      className="flex flex-1 flex-col items-center justify-center gap-2 px-4 py-14 text-xs text-subtle"
    >
      <TappyMascot mood="thinking" className="h-16 w-16" />
      <span>Executing request...</span>
    </div>
  );
}
