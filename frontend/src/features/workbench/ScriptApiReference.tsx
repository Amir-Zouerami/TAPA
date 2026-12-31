import { apiGroupsFor } from '@/shared/lib/scriptApiDocs';
import { FOCUS_RING as focusRing } from '@/shared/ui/focusRing';

/** Collapsible cheat sheet for the script API available to the given kind of script. */
export function ScriptApiReference({ kind }: { kind: 'pre' | 'test' }) {
  return (
    <details className="mt-1.5 rounded border border-line bg-canvas text-[11px]">
      <summary
        className={`cursor-pointer rounded px-2 py-1 text-muted hover:text-ink ${focusRing}`}
      >
        Script API reference
      </summary>

      <div className="flex max-h-56 flex-col gap-3 overflow-y-auto border-t border-line p-2">
        {apiGroupsFor(kind).map((group) => (
          <section key={group.title}>
            <h5 className="mb-1 font-semibold text-ink">
              {group.title}
            </h5>

            <dl className="flex flex-col gap-1.5">
              {group.entries.map((entry) => (
                <div key={entry.signature}>
                  <dt className="font-mono text-ink">
                    {entry.signature}
                  </dt>
                  <dd className="text-subtle">{entry.description}</dd>
                </div>
              ))}
            </dl>
          </section>
        ))}
      </div>
    </details>
  );
}
