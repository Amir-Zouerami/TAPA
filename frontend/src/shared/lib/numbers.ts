/**
 * Clamps to an inclusive integer range; non-finite input collapses to `min`.
 */
export function clampInt(value: number, min: number, max: number): number {
  if (!Number.isFinite(value)) return min;

  return Math.max(min, Math.min(max, Math.trunc(value)));
}

/**
 * Resolves the text a user typed into a number field. Empty or unparsable
 * drafts fall back to `fallback` so committing never yields NaN.
 */
export function commitIntDraft(
  draft: string,
  min: number,
  max: number,
  fallback: number,
): number {
  const parsed = Number.parseInt(draft, 10);

  if (Number.isNaN(parsed)) return clampInt(fallback, min, max);

  return clampInt(parsed, min, max);
}
