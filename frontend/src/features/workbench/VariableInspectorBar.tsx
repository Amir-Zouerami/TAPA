import { useState, useEffect } from 'react';

import { toneText } from '@/shared/ui/toneStyles';
import { ActionButton } from '@/shared/ui/Button';
import type { ResolvedVariable } from '@/shared/types/domain';
import { FOCUS_RING as focusRing } from '@/shared/ui/focusRing';

import { REVEAL_TIMEOUT_MS } from './constants';

interface VariableInspectorBarProps {
  vars: ResolvedVariable[];
  onDismiss: () => void;
}

/**
 * Shows how the {{variables}} in the URL resolve. Values of variables the
 * backend flags as secret (keychain-backed or external secret references) are
 * masked, with a reveal toggle that closes itself after a short timeout;
 * ordinary values are shown as-is.
 */
export function VariableInspectorBar({
  vars,
  onDismiss,
}: VariableInspectorBarProps) {
  const [revealed, setRevealed] = useState<ReadonlySet<string>>(new Set());

  useEffect(() => {
    if (revealed.size === 0) return;

    const timer = window.setTimeout(() => {
      setRevealed(new Set());
    }, REVEAL_TIMEOUT_MS);

    return () => {
      window.clearTimeout(timer);
    };
  }, [revealed]);

  const toggle = (name: string) => {
    setRevealed((prev) => {
      const next = new Set(prev);

      if (next.has(name)) next.delete(name);
      else next.add(name);

      return next;
    });
  };

  return (
    <div className="flex flex-wrap items-center justify-between gap-2 rounded border border-line bg-canvas px-3 py-1.5 text-xs">
      <div className="flex flex-wrap gap-3 font-mono">
        {vars.length === 0 ? (
          <span className="text-subtle">
            No {'{{variables}}'} detected in URL.
          </span>
        ) : (
          vars.map((v) => {
            const shown = !v.isSecret || revealed.has(v.name);

            return (
              <span key={v.name} className="inline-flex items-center gap-1">
                <span className={toneText.warn}>{`{{${v.name}}}`}</span>
                <span>=</span>
                <span className={v.found ? toneText.ok : toneText.danger}>
                  {!v.found ? 'UNRESOLVED' : shown ? v.value : '••••••••'}
                </span>
                <span className="text-subtle">({v.scope})</span>
                {v.found && v.isSecret && (
                  <ActionButton
                    onClick={() => {
                      toggle(v.name);
                    }}
                    aria-pressed={shown}
                    aria-label={`${shown ? 'Hide' : 'Reveal'} value of ${v.name}`}
                    className={`rounded px-1 text-[10px] text-subtle hover:text-ink ${focusRing}`}
                  >
                    {shown ? 'Hide' : 'Reveal'}
                  </ActionButton>
                )}
              </span>
            );
          })
        )}
      </div>

      <ActionButton
        onClick={onDismiss}
        className={`text-subtle hover:text-ink ${focusRing}`}
      >
        Dismiss
      </ActionButton>
    </div>
  );
}
