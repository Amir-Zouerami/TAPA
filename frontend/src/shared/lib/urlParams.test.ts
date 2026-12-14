import { it, expect, describe } from 'vitest';

import type { HttpRequest } from '@/shared/types/domain';

import { normalizeHttpRequest } from './requestNormalize';
import {
  matchesShortcut,
  detectPathParams,
  syncQueryParamsToUrl,
  syncUrlToQueryParams,
} from './urlParams';

describe('urlParams & shortcut helpers', () => {
  it('syncs URL query string to params and back preserving disabled rows', () => {
    const initial = syncUrlToQueryParams(
      'https://api.test/users?page=2&sort=asc',
      [
        {
          id: 'disabled-1',
          key: 'debug',
          value: '1',
          enabled: false,
          isSecret: true,
        },
      ],
    );
    expect(initial).toHaveLength(3);
    expect(initial[0]?.key).toBe('page');
    expect(initial[1]?.value).toBe('asc');
    expect(initial[2]?.enabled).toBe(false);

    const rebuilt = syncQueryParamsToUrl(
      'https://api.test/users?page=2&sort=asc',
      initial,
    );
    expect(rebuilt).toBe('https://api.test/users?page=2&sort=asc');
  });

  it('escapes delimiters outside {{vars}} without stripping variables', () => {
    const rebuilt = syncQueryParamsToUrl('https://api.test/search', [
      { id: '1', key: 'q', value: '{{token}}&admin=true', enabled: true },
    ]);
    expect(rebuilt).toBe('https://api.test/search?q={{token}}%26admin%3Dtrue');
  });

  it('detects :id and {orgId} path parameters while ignoring {{baseUrl}} and fragments', () => {
    const detected = detectPathParams(
      'https://{{baseUrl}}/orgs/{orgId}/users/:userId#top',
      [],
    );
    expect(detected.map((d) => d.key)).toEqual(['orgId', 'userId']);
    expect(detectPathParams('https://api.test/plain#frag', detected)).toEqual(
      [],
    );
  });

  it('normalizes Go null slices into empty arrays for History replay safety', () => {
    const goNullPayload = JSON.parse(
      '{"id":"req-1","url":"https://api.test","queryParams":null,"pathParams":null,"headers":null,"cookies":null,"formData":null}',
    ) as Partial<HttpRequest>;
    const norm = normalizeHttpRequest(goNullPayload);
    expect(norm.pathParams).toEqual([]);
    expect(norm.queryParams).toEqual([]);
    expect(norm.headers).toEqual([]);
    expect(norm.cookies).toEqual([]);
    expect(norm.formData).toEqual([]);
  });

  it('matches Mod+Shift+F shortcut chords across ctrl/meta', () => {
    const ev = new KeyboardEvent('keydown', {
      key: 'F',
      ctrlKey: true,
      shiftKey: true,
    });
    expect(matchesShortcut(ev, 'Mod+Shift+F')).toBe(true);
    expect(matchesShortcut(ev, 'Mod+F')).toBe(false);
  });
});

describe('query encoding fidelity', () => {
  const row = (key: string, value: string) => ({
    id: key,
    key,
    value,
    enabled: true,
  });

  it('keeps readable delimiters and +, but still encodes structural characters', () => {
    const url = syncQueryParamsToUrl('https://x.test/a', [
      row('q', 'a+b'),
      row('ids', '1,2'),
      row('path', '/x:y@z'),
      row('bad', 'a&b=c#d'),
    ]);
    expect(url).toBe(
      'https://x.test/a?q=a+b&ids=1,2&path=/x:y@z&bad=a%26b%3Dc%23d',
    );
  });

  it('preserves {{variables}} verbatim', () => {
    const url = syncQueryParamsToUrl('https://x.test/a', [
      row('k', '{{token}}'),
    ]);
    expect(url).toBe('https://x.test/a?k={{token}}');
  });
});
