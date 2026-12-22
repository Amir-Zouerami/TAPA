import type { UserSettings } from '@/shared/types/domain';

export interface NumericRange {
  min: number;
  max: number;
}

type NumericSettingKey =
  | 'uiFontSize'
  | 'maxHistory'
  | 'maxRedirects'
  | 'editorFontSize'
  | 'defaultTimeoutMs';

/** Accepted ranges; the UI clamps to these so a typo cannot lock users out. */
export const SETTING_RANGES: Record<NumericSettingKey, NumericRange> = {
  uiFontSize: { min: 11, max: 20 },
  editorFontSize: { min: 10, max: 24 },
  maxHistory: { min: 20, max: 10000 },
  defaultTimeoutMs: { min: 500, max: 300000 },
  maxRedirects: { min: 0, max: 50 },
};

/**
 * Parses free text into an integer within range. Empty or non-numeric text
 * falls back to the previous value rather than silently becoming zero.
 */
export function clampInput(
  text: string,
  range: NumericRange,
  fallback: number,
): number {
  const parsed = Number.parseInt(text, 10);

  if (Number.isNaN(parsed)) return fallback;

  return Math.min(range.max, Math.max(range.min, parsed));
}

/** Overlays untouched-field-preserving edits on top of the saved settings. */
export function applyEdits(
  saved: UserSettings,
  edits: Partial<UserSettings>,
): UserSettings {
  return { ...saved, ...edits };
}

/** Extracts a user-facing message from an unknown thrown value. */
export function errorMessage(err: unknown, fallback: string): string {
  return err instanceof Error ? err.message : fallback;
}
