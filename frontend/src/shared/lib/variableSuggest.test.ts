import { it, expect, describe } from 'vitest';

import type { KeyValue, Environment } from '@/shared/types/domain';

import {
  applySuggestion,
  findOpenTemplate,
  type OpenTemplate,
  filterSuggestions,
  BUILT_IN_VARIABLES,
  collectVariableSuggestions,
} from './variableSuggest';

const kv = (key: string, enabled = true): KeyValue => ({
  id: key,
  key,
  value: 'x',
  enabled,
});
const env = (id: string, vars: KeyValue[], isGlobal = false): Environment => ({
  id,
  name: id,
  isGlobal,
  variables: vars,
  updatedAt: '',
});

/** The open template of a text the test knows has one. */
function open(text: string, caret: number): OpenTemplate {
  const found = findOpenTemplate(text, caret);

  if (!found) throw new Error(`no open template in ${text}`);

  return found;
}

describe('findOpenTemplate', () => {
  it('finds a reference being typed', () => {
    expect(findOpenTemplate('https://{{ho', 12)).toEqual({
      start: 10,
      prefix: 'ho',
    });
    expect(findOpenTemplate('{{', 2)).toEqual({ start: 2, prefix: '' });
    expect(findOpenTemplate('a {{ my.var', 11)).toEqual({
      start: 4,
      prefix: 'my.var',
    });
  });

  it('ignores closed references and unrelated text', () => {
    expect(findOpenTemplate('{{host}}/x', 10)).toBeNull();
    expect(findOpenTemplate('plain text', 5)).toBeNull();
    expect(findOpenTemplate('{{host}} and {', 14)).toBeNull();
    expect(findOpenTemplate('{{a/b', 5)).toBeNull();
  });

  it('only looks before the caret', () => {
    expect(findOpenTemplate('{{ho}}', 4)).toEqual({ start: 2, prefix: 'ho' });
    expect(findOpenTemplate('{{ho}}', 6)).toBeNull();
  });
});

describe('filterSuggestions', () => {
  const all = [
    { name: 'baseUrl', source: 'environment' as const },
    { name: 'token', source: 'global' as const },
    { name: 'authToken', source: 'collection' as const },
    ...BUILT_IN_VARIABLES,
  ];

  it('ranks prefix matches before substring matches', () => {
    expect(filterSuggestions(all, 'to').map((s) => s.name)).toEqual([
      'token',
      'authToken',
    ]);
  });

  it('is case-insensitive and lists everything for an empty prefix', () => {
    expect(filterSuggestions(all, 'BASE').map((s) => s.name)).toEqual([
      'baseUrl',
    ]);
    expect(filterSuggestions(all, '', 100)).toHaveLength(all.length);
  });

  it('does not offer a name that was typed in full already', () => {
    expect(filterSuggestions(all, 'token').map((s) => s.name)).toEqual([
      'authToken',
    ]);
  });

  it('caps the list', () => {
    expect(filterSuggestions(all, '', 3)).toHaveLength(3);
  });
});

describe('applySuggestion', () => {
  it('replaces the typed part and closes the braces', () => {
    expect(
      applySuggestion('GET {{ba', 8, open('GET {{ba', 8), 'baseUrl'),
    ).toEqual({
      text: 'GET {{baseUrl}}',
      caret: 15,
    });
  });

  it('keeps existing closing braces and the text after them', () => {
    const text = '{{ba}}/users';
    expect(applySuggestion(text, 4, open(text, 4), 'baseUrl')).toEqual({
      text: '{{baseUrl}}/users',
      caret: 11,
    });
  });
});

describe('collectVariableSuggestions', () => {
  it('merges scopes, lists a name once, and skips disabled rows', () => {
    const list = collectVariableSuggestions(
      [
        env('dev', [kv('host'), kv('off', false)]),
        env('other', [kv('ignored')]),
        env('g', [kv('host'), kv('region')], true),
      ],
      'dev',
      { variables: [kv('apiKey'), kv('host')] },
    );
    const byName = Object.fromEntries(list.map((s) => [s.name, s.source]));

    expect(byName.host).toBe('environment');
    expect(byName.apiKey).toBe('collection');
    expect(byName.region).toBe('global');
    expect(byName.$uuid).toBe('built-in');
    expect(byName.off).toBeUndefined();
    expect(byName.ignored).toBeUndefined();
  });
});

describe('fake data suggestions', () => {
  const all = collectVariableSuggestions([], '', undefined);

  it('stay out of the way until the user types toward them', () => {
    expect(filterSuggestions(all, '').every((s) => s.source !== 'faker')).toBe(
      true,
    );
    expect(filterSuggestions(all, 'ba').every((s) => s.source !== 'faker')).toBe(
      true,
    );
  });

  it('complete $faker names, English and Persian', () => {
    const en = filterSuggestions(all, '$faker.person.full');
    expect(en.map((s) => s.name)).toContain('$faker.person.fullName');

    const bare = filterSuggestions(all, 'faker.fa.iran.nat');
    expect(bare.map((s) => s.name)).toContain('$faker.fa.iran.nationalId');
  });

  it('cover the Iran helpers', () => {
    const names = all.map((s) => s.name);
    for (const m of ['nationalId', 'mobile', 'postalCode', 'bankCard', 'sheba']) {
      expect(names).toContain(`$faker.iran.${m}`);
    }
  });
});
