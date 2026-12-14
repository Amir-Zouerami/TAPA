import { it, expect, describe } from 'vitest';

import type { HttpRequest } from '@/shared/types/domain';

import { isSensitiveName } from './sensitive';
import { scrubUrl, scrubRequest } from './scrub';
import { stripSecrets } from './sessionPersistence';
import { normalizeHttpRequest } from './requestNormalize';

// The same lists as internal/adapters/httpx/sensitive/sensitive_test.go: both sides must agree.
const SENSITIVE = [
  'Authorization',
  'X-Api-Key',
  'x-csrf-token',
  'X-Amz-Security-Token',
  'X-Vault-Token',
  'access_key',
  'client_secret',
  'refresh_token',
  'id_token',
  'signature',
  'sig',
  'key',
  'apiKey',
  'Cookie',
  'password',
  'X-Auth-Token',
  'accessKey',
];
const PLAIN = [
  'Content-Type',
  'Accept',
  'User-Agent',
  'page',
  'limit',
  'author',
  'Keep-Alive',
  '',
];

function makeRequest(over: Partial<HttpRequest>): HttpRequest {
  return normalizeHttpRequest(
    {
      id: 'r1',
      collectionId: 'c1',
      name: 'n',
      method: 'POST',
      url: 'https://x.test',
      ...over,
    },
    undefined,
  );
}

describe('sensitive names (parity with the backend rule)', () => {
  it.each(SENSITIVE)('flags %s', (name) => {
    expect(isSensitiveName(name)).toBe(true);
  });

  it.each(PLAIN)('keeps %j', (name) => {
    expect(isSensitiveName(name)).toBe(false);
  });
});

describe('scrubUrl', () => {
  it('redacts URL passwords and sensitive query values but keeps templates and the rest', () => {
    expect(
      scrubUrl(
        'https://u:hunter2@api.test/v1?page=2&api_key=abc&token={{tok}}&x=a%20b#frag',
      ),
    ).toBe(
      'https://u:***REDACTED***@api.test/v1?page=2&api_key=***REDACTED***&token={{tok}}&x=a%20b#frag',
    );
  });
});

describe('draft persistence never writes credentials', () => {
  it('strips headers beyond Authorization, cookies, URL, bodies and proxy credentials', () => {
    const draft = stripSecrets(
      makeRequest({
        url: 'https://api.test/x?api_key=URLSECRET&page=1',
        proxyUrl: 'http://p:PROXYSECRET@127.0.0.1:8080',
        bodyFormat: 'json',
        body: '{"password":"BODYSECRET","name":"ok"}',
        headers: [
          { id: 'h1', key: 'X-Api-Key', value: 'HDRSECRET', enabled: true },
          { id: 'h2', key: 'Accept', value: 'application/json', enabled: true },
        ],
        cookies: [
          { id: 'c1', key: 'session_id', value: 'COOKIESECRET', enabled: true },
        ],
        auth: { type: 'bearer', bearerToken: 'AUTHSECRET' },
      }),
    );

    const dump = JSON.stringify(draft);
    for (const secret of [
      'URLSECRET',
      'PROXYSECRET',
      'BODYSECRET',
      'HDRSECRET',
      'COOKIESECRET',
      'AUTHSECRET',
    ]) {
      expect(dump).not.toContain(secret);
    }

    expect(draft.url).toContain('page=1');
    expect(draft.headers[1]?.value).toBe('application/json');
    expect(draft.body).toContain('"name": "ok"');
    // Removed values are blank, never the marker, so a restored draft cannot send "***REDACTED***".
    expect(dump).not.toContain('REDACTED');
  });

  it('scrubRequest uses the visible marker for display', () => {
    const out = scrubRequest(
      makeRequest({
        headers: [
          { id: 'h', key: 'Authorization', value: 'Bearer s', enabled: true },
        ],
      }),
    );
    expect(out.headers[0]?.value).toBe('***REDACTED***');
  });
});
