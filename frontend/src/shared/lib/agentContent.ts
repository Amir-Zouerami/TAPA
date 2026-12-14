import { SCRIPT_API } from './scriptApiDocs';

/** Marks the part of `guide.md` that is generated from the script API reference. */
export const GUIDE_API_START = '<!-- api:start -->';
export const GUIDE_API_END = '<!-- api:end -->';

const SCOPE_LABEL = {
  pre: 'pre-request scripts',
  test: 'test scripts',
  both: 'pre-request and test scripts',
} as const;

/**
 * The script API reference as Markdown for agents, rendered from the same data the editor
 * reference and the Guide page use, so the three cannot drift apart.
 */
export function renderGuideApiReference(): string {
  const groups = SCRIPT_API.map((group) => {
    const rows = group.entries
      .map((e) => `- \`${e.signature}\`: ${e.description}`)
      .join('\n');

    return `### ${group.title} (${SCOPE_LABEL[group.scope]})\n\n${rows}`;
  });

  return groups.join('\n\n');
}

/** Replaces the generated block of `guide.md` and leaves the hand-written text around it alone. */
export function withGeneratedApiReference(guide: string): string {
  const start = guide.indexOf(GUIDE_API_START);
  const end = guide.indexOf(GUIDE_API_END);
  if (start < 0 || end < start) {
    throw new Error(
      `guide.md needs ${GUIDE_API_START} and ${GUIDE_API_END} markers`,
    );
  }

  return `${guide.slice(0, start + GUIDE_API_START.length)}\n\n${renderGuideApiReference()}\n\n${guide.slice(end)}`;
}
