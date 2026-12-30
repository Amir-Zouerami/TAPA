/** Separates the visible label from a unique suffix inside a palette item's `value`. */
export const PALETTE_ID_SEPARATOR = '\u0000';

const FIELD_WEIGHT = [1, 0.6, 0.3] as const;

function words(text: string): string[] {
  return text
    .toLowerCase()
    .split(/[^\p{L}\p{N}]+/u)
    .filter(Boolean);
}

function fieldScore(field: string, token: string, weight: number): number {
  let best = 0;

  for (const word of words(field)) {
    if (word === token) return weight;
    if (word.startsWith(token)) best = Math.max(best, weight * 0.8);
  }

  return best;
}

/**
 * Scores a palette item for a search. Every word typed must match the start of
 * a word in the item, so "about" finds "Help & about" and never "Workspace".
 * Fields rank in order: the label (the first part of `value`), then the keywords
 * (`keywords[0]`), then the description (`keywords[1]`). 0 hides the item.
 */
export function paletteScore(
  value: string,
  search: string,
  keywords: string[] = [],
): number {
  const tokens = words(search);
  if (tokens.length === 0) return 1;

  const fields = [
    value.split(PALETTE_ID_SEPARATOR)[0] ?? '',
    keywords[0] ?? '',
    keywords[1] ?? '',
  ];

  let total = 0;
  for (const token of tokens) {
    let best = 0;
    fields.forEach((field, i) => {
      best = Math.max(best, fieldScore(field, token, FIELD_WEIGHT[i] ?? 0.3));
    });
    if (best === 0) return 0;
    total += best;
  }

  return total / tokens.length;
}
