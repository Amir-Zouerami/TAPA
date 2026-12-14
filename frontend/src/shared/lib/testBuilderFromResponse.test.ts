import { it, expect, describe } from 'vitest';

import type { ExecutionResult } from '@/shared/types/domain';

import { generateTestsFromResponse } from './testBuilderFromResponse';

function makeResult(over: Partial<ExecutionResult> = {}): ExecutionResult {
  return {
    statusCode: 200,
    statusText: 'OK',
    headers: [{ key: 'Content-Type', value: 'application/json; charset=utf-8' }],
    body: JSON.stringify({ id: 42, name: 'Ada', active: true, extra: 'ignored' }),
    bodyBytes: 0,
    truncated: false,
    bodyID: '',
    timing: { dnsMs: 0, connectMs: 0, tlsMs: 0, ttfbMs: 0, totalMs: 12 },
    sizeBytes: 50,
    wireAudit: { url: '', method: 'GET', headers: [], bodyPreview: '', resolvedProxy: '' },
    scriptOutput: { assertions: [], consoleLogs: [], scriptError: '', envUpdates: {} },
    ...over,
  } as ExecutionResult;
}

describe('generateTestsFromResponse', () => {
  it('generates status, content-type, and up to 3 top-level JSON field checks', () => {
    const tests = generateTestsFromResponse(makeResult());
    expect(tests).toHaveLength(5);
    expect(tests[0]).toMatchObject({ target: { kind: 'status' }, operator: 'equals', value: '200' });
    expect(tests[1]).toMatchObject({
      target: { kind: 'header', name: 'Content-Type' },
      operator: 'contains',
      value: 'application/json',
    });
    expect(tests[2]).toMatchObject({ target: { kind: 'body', path: 'id' }, operator: 'isType', value: 'number' });
    expect(tests[3]).toMatchObject({ target: { kind: 'body', path: 'name' }, operator: 'isType', value: 'string' });
    expect(tests[4]).toMatchObject({ target: { kind: 'body', path: 'active' }, operator: 'isType', value: 'boolean' });
  });

  it('skips body checks when response is not JSON', () => {
    const tests = generateTestsFromResponse(makeResult({ body: 'hello world', headers: [] }));
    expect(tests).toHaveLength(1);
    expect(tests[0]?.target.kind).toBe('status');
  });
});
