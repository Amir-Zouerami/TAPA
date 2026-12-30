import type { ReactNode } from 'react';

export type ScopeKind = 'global' | 'environment' | 'collection';

const STEPS: readonly { kind: ScopeKind; label: string }[] = [
  { kind: 'environment', label: 'Environment' },
  { kind: 'collection', label: 'Collection' },
  { kind: 'global', label: 'Globals' },
];

const BADGE: Record<ScopeKind, { label: string; tone: string }> = {
  global: { label: 'Everywhere', tone: 'bg-info-soft text-info-ink' },
  environment: { label: 'Environment', tone: 'bg-ok-soft text-ok-ink' },
  collection: { label: 'Collection', tone: 'bg-warn-soft text-warn-ink' },
};

/** One plain sentence for each scope, so nobody needs the docs to know what it does. */
export function scopeBlurb(kind: ScopeKind, name: string): string {
  switch (kind) {
    case 'global':
      return 'Variables every request can use, whichever environment is selected. If an environment or a collection defines the same name, theirs is used instead.';
    case 'environment':
      return `Used while “${name}” is the selected environment (the menu in the top bar). They win over collection and global variables with the same name.`;
    case 'collection':
      return `Shared by every request in “${name}”. An environment variable with the same name wins; these win over globals.`;
  }
}

/** Which value wins when one name is defined in several places, with the open scope lit. */
export function PrecedenceStrip({ current }: { current: ScopeKind }) {
  return (
    <div
      className="flex flex-wrap items-center gap-1.5 text-[12px]"
      aria-label="Which value wins: environment, then collection, then globals"
    >
      <span className="mr-1 text-muted">Which value wins:</span>
      {STEPS.map((step, i) => (
        <span key={step.kind} className="flex items-center gap-1.5">
          {i > 0 && <span className="text-subtle">›</span>}
          <span
            className={`rounded-md px-2 py-0.5 font-semibold ${
              step.kind === current
                ? 'bg-accent text-on-accent'
                : 'bg-sunken text-muted'
            }`}
          >
            {step.label}
          </span>
        </span>
      ))}
      <span className="ml-1 text-subtle">(left wins)</span>
    </div>
  );
}

interface ScopeHeaderProps {
  kind: ScopeKind;
  title: string;
  /** Right-aligned actions (for example "New environment"). */
  actions?: ReactNode;
  /** Small notes next to the badge, such as "Active". */
  extra?: ReactNode;
}

/** Title, scope badge, one-sentence meaning and the precedence strip for the open scope. */
export function ScopeHeader({ kind, title, actions, extra }: ScopeHeaderProps) {
  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div className="min-w-0">
          <div className="flex flex-wrap items-center gap-2">
            <span
              className={`rounded-md px-2 py-0.5 text-[11px] font-bold tracking-[0.06em] uppercase ${BADGE[kind].tone}`}
            >
              {BADGE[kind].label}
            </span>
            {extra}
          </div>
          <h1 className="mt-1 truncate text-[26px] font-extrabold tracking-[-0.025em] text-ink">
            {title}
          </h1>
        </div>
        {actions}
      </div>

      <p className="max-w-[680px] text-[13.5px] leading-relaxed text-muted">
        {scopeBlurb(kind, title)}
      </p>

      <PrecedenceStrip current={kind} />
    </div>
  );
}
