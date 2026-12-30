import { it, expect, describe } from 'vitest';

import type { ExecutionResult } from '@/shared/types/domain';

import { suggestExampleName, buildExampleSnapshot } from './exampleSnapshot';

const result = {
  statusCode: 404,
  statusText: '404 Not Found',
  protocol: 'HTTP/2',
  contentType: 'application/json',
  headers: [{ id: 'h', key: 'X-Id', value: '1', enabled: true }],
  cookies: [{ id: 'c', key: 'sid', value: 'x', enabled: true }],
  body: '{"error":"nope"}',
  sizeBytes: 16,
  timing: { totalMs: 42.4 },
  wireAudit: {
    method: 'GET',
    url: 'https://api.example.com/x',
    headers: [{ id: 'a', key: 'Accept', value: '*/*', enabled: true }],
    bodyPreview: '',
  },
} as unknown as ExecutionResult;

describe('suggestExampleName', () => {
  it('names it after the status', () => {
    expect(suggestExampleName(result, [])).toBe('404 Not Found');
    expect(suggestExampleName({ statusCode: 200, statusText: '' }, [])).toBe(
      '200 Example',
    );
  });

  it('numbers a name that is taken', () => {
    expect(suggestExampleName(result, ['404 Not Found'])).toBe(
      '404 Not Found (2)',
    );
    expect(
      suggestExampleName(result, ['404 Not Found', '404 Not Found (2)']),
    ).toBe('404 Not Found (3)');
  });
});

describe('buildExampleSnapshot', () => {
  it('keeps the whole exchange and trims the name', () => {
    const ex = buildExampleSnapshot(result, 'req-1', '  Missing user ');

    expect(ex).toMatchObject({
      requestId: 'req-1',
      name: 'Missing user',
      statusCode: 404,
      statusText: '404 Not Found',
      protocol: 'HTTP/2',
      contentType: 'application/json',
      body: '{"error":"nope"}',
      sizeBytes: 16,
      durationMs: 42.4,
      request: { method: 'GET', url: 'https://api.example.com/x' },
    });
    expect(ex.headers).toHaveLength(1);
    expect(ex.cookies).toHaveLength(1);
    expect(ex.request?.headers[0]?.key).toBe('Accept');
  });
});
