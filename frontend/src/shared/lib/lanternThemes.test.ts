import { it, expect, describe } from 'vitest';

import { DARK, LIGHT, lanternDark, lanternLight } from './lanternThemes';

/** WCAG relative luminance of #rrggbb. */
function luminance(hex: string): number {
  const channel = (i: number) => {
    const c = parseInt(hex.slice(1 + i * 2, 3 + i * 2), 16) / 255;

    return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  };

  return 0.2126 * channel(0) + 0.7152 * channel(1) + 0.0722 * channel(2);
}

function contrast(a: string, b: string): number {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x) as [number, number];

  return (hi + 0.05) / (lo + 0.05);
}

describe('Lantern code themes', () => {
  it('are a dark and a light theme with a transparent editor background', () => {
    expect(lanternDark.type).toBe('dark');
    expect(lanternLight.type).toBe('light');

    for (const theme of [lanternDark, lanternLight]) {
      expect(theme.colors?.['editor.background']).toBe('#00000000');
      expect(theme.settings.length).toBeGreaterThan(10);
    }
  });

  it('keep brackets in the punctuation colour and colour JSON literals like other constants', () => {
    expect(lanternDark.colors?.['editorBracketHighlight.foreground1']).toBe(DARK.muted);
    expect(lanternLight.colors?.['editorBracketHighlight.foreground3']).toBe(LIGHT.muted);

    const json = lanternDark.settings.find((s) => Array.isArray(s.scope) && s.scope.includes('keyword.json'));
    expect(json?.settings.foreground).toBe(DARK.constant);
  });

  it('colour every common token kind', () => {
    const scopes = lanternDark.settings.flatMap((s) =>
      Array.isArray(s.scope) ? s.scope : s.scope ? [s.scope] : [],
    );

    for (const needed of ['comment', 'keyword', 'string', 'constant.numeric', 'constant.language', 'support.type.property-name', 'entity.name.function', 'entity.name.tag']) {
      expect(scopes, needed).toContain(needed);
    }
  });

  it('keep code readable on the app background in both modes', () => {
    const readable = ['fg', 'keyword', 'string', 'number', 'constant', 'fn', 'key', 'type', 'tag'] as const;

    for (const key of readable) {
      expect(contrast(DARK[key], '#131417'), `dark ${key}`).toBeGreaterThanOrEqual(4.5);
      expect(contrast(DARK[key], '#1a1b1f'), `dark surface ${key}`).toBeGreaterThanOrEqual(4.5);
      expect(contrast(LIGHT[key], '#ffffff'), `light ${key}`).toBeGreaterThanOrEqual(4.5);
      expect(contrast(LIGHT[key], '#f6f7fa'), `light canvas ${key}`).toBeGreaterThanOrEqual(4.5);
    }

    // Comments may be quieter, but must stay legible.
    expect(contrast(DARK.muted, '#131417')).toBeGreaterThanOrEqual(4.5);
    expect(contrast(LIGHT.muted, '#ffffff')).toBeGreaterThanOrEqual(4.5);
  });

  it('use the app syntax colours for keys, strings, numbers and booleans', () => {
    expect(DARK.key).toBe('#60a5fa');
    expect(DARK.string).toBe('#5eead4');
    expect(DARK.number).toBe('#fb923c');
    expect(DARK.constant).toBe('#fda4af');
    expect(LIGHT.key).toBe('#2f5fe6');
    expect(LIGHT.string).toBe('#0b7a6c');
    expect(LIGHT.constant).toBe('#b3204f');
  });
});
