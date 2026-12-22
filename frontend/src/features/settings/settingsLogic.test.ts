import { it, expect } from 'vitest';

import { clampInput, applyEdits, SETTING_RANGES } from './settingsLogic';

it('clamps to range and falls back on garbage', () => {
  const r = SETTING_RANGES.uiFontSize;

  expect(clampInput('200', r, 14)).toBe(20);
  expect(clampInput('1', r, 14)).toBe(11);
  expect(clampInput('', r, 14)).toBe(14);
  expect(clampInput('15', r, 14)).toBe(15);
});

it('keeps external changes on untouched fields', () => {
  const saved = { theme: 'dark', uiFontSize: 14 } as never;
  const merged = applyEdits(saved, { uiFontSize: 16 });

  expect(merged).toEqual({ theme: 'dark', uiFontSize: 16 });
});
