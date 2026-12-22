import { it, expect, describe } from 'vitest';

import type { HttpRequest } from '@/shared/types/domain';

import { isHttpMethod, parseDeepLinkAction } from './parseDeepLinkAction';

const request = { id: 'r1', collectionId: 'c1' } as HttpRequest;

const ctx = {
  collections: [{ id: 'c1' }],
  environments: [{ id: 'e1' }],
  requests: [request],
  schematicaInstances: [{ id: 's1' }],
};

describe('parseDeepLinkAction', () => {
  it('opens an existing request', () => {
    expect(
      parseDeepLinkAction({ kind: 'request', targetId: 'r1' }, ctx),
    ).toEqual({ type: 'open-request', request });
  });

  it('reports a missing request', () => {
    expect(
      parseDeepLinkAction({ kind: 'request', targetId: 'nope' }, ctx).type,
    ).toBe('not-found');
  });

  it('rejects an unknown environment', () => {
    expect(
      parseDeepLinkAction({ kind: 'env', targetId: 'zzz' }, ctx).type,
    ).toBe('not-found');
  });

  it('picks the first request of a collection', () => {
    expect(
      parseDeepLinkAction({ kind: 'collection', targetId: 'c1' }, ctx),
    ).toEqual({ type: 'open-collection', firstRequest: request });
  });

  it('falls back to GET for unsupported methods', () => {
    expect(
      parseDeepLinkAction(
        { kind: 'send', url: 'https://x.test', method: 'brew' },
        ctx,
      ),
    ).toEqual({ type: 'send', method: 'GET', url: 'https://x.test' });
  });

  it('upper-cases valid methods', () => {
    expect(
      parseDeepLinkAction(
        { kind: 'send', url: 'https://x.test', method: 'post' },
        ctx,
      ),
    ).toMatchObject({ method: 'POST' });
  });

  it('requires schematica project id', () => {
    expect(
      parseDeepLinkAction({ kind: 'schematica', targetId: 's1' }, ctx).type,
    ).toBe('not-found');
  });
});

describe('isHttpMethod', () => {
  it('accepts known and rejects unknown', () => {
    expect(isHttpMethod('PATCH')).toBe(true);
    expect(isHttpMethod('TRACE')).toBe(false);
  });
});
