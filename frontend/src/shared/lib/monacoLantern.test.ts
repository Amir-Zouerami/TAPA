import { it, expect, describe } from 'vitest';

import { lanternDark, lanternLight } from './lanternThemes';
import { pickScope, ruleScopes, toMonacoTheme } from './monacoLantern';

describe('toMonacoTheme', () => {
  const dark = toMonacoTheme(lanternDark);
  const light = toMonacoTheme(lanternLight);

  it('keeps the base and the transparent editor background', () => {
    expect(dark.base).toBe('vs-dark');
    expect(light.base).toBe('vs');
    expect(dark.colors['editor.background']).toBe('#00000000');
  });

  it('turns every scoped setting into a rule with no # in the colour', () => {
    const fn = dark.rules.find((r) => r.token === 'entity.name.function');
    expect(fn?.foreground).toBe('93c5fd');

    const comment = dark.rules.find((r) => r.token === 'comment');
    expect(comment?.fontStyle).toBe('italic');

    expect(dark.rules.every((r) => !r.foreground?.startsWith('#'))).toBe(true);
    expect(dark.rules.length).toBe(light.rules.length);
  });

  it('colours the same scopes in both modes, only with different colours', () => {
    expect(dark.rules.map((r) => r.token)).toEqual(light.rules.map((r) => r.token));
    expect(dark.rules.find((r) => r.token === 'string')?.foreground).not.toBe(
      light.rules.find((r) => r.token === 'string')?.foreground,
    );
  });
});

describe('pickScope', () => {
  const known = ruleScopes(lanternDark);

  it('uses the innermost scope that has a rule, through its prefixes', () => {
    expect(
      pickScope(['source.js', 'meta.function-call.js', 'entity.name.function.js'], known),
    ).toBe('entity.name.function.js');
    expect(pickScope(['source.js', 'constant.numeric.decimal.js'], known)).toBe(
      'constant.numeric.decimal.js',
    );
  });

  it('skips inner scopes without a rule and falls back outward', () => {
    expect(pickScope(['source.js', 'string.quoted.double.js', 'unknown.thing.js'], known)).toBe(
      'string.quoted.double.js',
    );
  });

  it('returns empty when nothing is coloured', () => {
    expect(pickScope(['source.js'], known)).toBe('');
    expect(pickScope([], known)).toBe('');
  });
});
