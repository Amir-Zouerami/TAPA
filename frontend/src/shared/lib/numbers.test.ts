import { it, expect, describe } from 'vitest';

import { clampInt, commitIntDraft } from './numbers';

describe('numbers', () => {
  it('clamps and truncates', () => {
    expect(clampInt(500, 1, 200)).toBe(200);
    expect(clampInt(-3, 1, 200)).toBe(1);
    expect(clampInt(Number.NaN, 1, 200)).toBe(1);
    expect(clampInt(5.9, 1, 200)).toBe(5);
  });

  it('commits drafts, falling back when empty and clamping to the minimum', () => {
    expect(commitIntDraft('5000', 100, 9999, 30)).toBe(5000);
    expect(commitIntDraft('', 100, 9999, 3000)).toBe(3000);
    expect(commitIntDraft('5', 100, 9999, 3000)).toBe(100);
    expect(commitIntDraft('5000', 100, Number.MAX_SAFE_INTEGER, 3000)).toBe(
      5000,
    );
  });
});
