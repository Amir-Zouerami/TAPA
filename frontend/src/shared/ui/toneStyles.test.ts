import { it, expect, describe } from 'vitest';

import { toneBox, toneText, statusToneClass } from './toneStyles';

describe('toneStyles', () => {
  it('maps tones to ink text and soft box classes', () => {
    expect(toneText.ok).toBe('text-ok-ink');
    expect(toneText.warn).toBe('text-warn-ink');
    expect(toneText.danger).toBe('text-danger-ink');
    expect(toneText.info).toBe('text-info-ink');
    expect(toneText.neutral).toBe('text-muted');
    expect(toneBox.danger).toContain('bg-danger-soft');
    expect(toneBox.warn).toContain('bg-warn-soft');
  });

  it('colours HTTP status codes by class', () => {
    expect(statusToneClass(0)).toBe(toneText.danger);
    expect(statusToneClass(500)).toBe(toneText.danger);
    expect(statusToneClass(404)).toBe(toneText.danger);
    expect(statusToneClass(302)).toBe(toneText.warn);
    expect(statusToneClass(200)).toBe(toneText.ok);
    expect(statusToneClass(101)).toBe(toneText.info);
  });
});
