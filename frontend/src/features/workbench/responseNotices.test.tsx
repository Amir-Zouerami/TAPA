import { it, vi, expect, describe } from 'vitest';
import { render, screen } from '@testing-library/react';

import type { ExecutionResult } from '@/shared/types/domain';

import { WireAuditTab } from './WireAuditTab';
import { ResponseInspector } from './ResponseInspector';

vi.mock('./ResponseBodyView', () => ({ ResponseBodyView: () => <div /> }));
vi.mock('./ResponseMetricsBar', () => ({ ResponseMetricsBar: () => <div /> }));

function result(over: Partial<ExecutionResult> = {}): ExecutionResult {
  return {
    statusCode: 200,
    statusText: 'OK',
    protocol: 'HTTP/1.1',
    contentType: 'application/json',
    headers: [],
    cookies: [],
    body: '{}',
    bodyTruncated: false,
    sizeBytes: 2,
    isBinary: false,
    timing: {
      dnsLookupMs: 0,
      tcpConnectMs: 0,
      tlsHandshakeMs: 0,
      ttfbMs: 0,
      downloadMs: 0,
      totalMs: 0,
      connectionReused: false,
    },
    redirectHops: [],
    wireAudit: { method: 'GET', url: 'http://x.test/', headers: [] },
    scriptOutput: { consoleLogs: [], assertions: [] },
    executedAt: '2026-01-01T00:00:00Z',
    ...over,
  };
}

function inspector(method: string, res: ExecutionResult) {
  return (
    <ResponseInspector
      tabId="t1"
      requestId="r1"
      collectionId="c1"
      method={method}
      result={res}
      executing={false}
      error={null}
      theme="lantern-dark"
      fontSize={13}
    />
  );
}

describe('QUERY support notice', () => {
  it('warns when a QUERY request gets 405 or 501', () => {
    const { rerender } = render(
      inspector('QUERY', result({ statusCode: 405 })),
    );
    expect(screen.getByText(/may not support QUERY/i)).toBeTruthy();

    rerender(inspector('QUERY', result({ statusCode: 501 })));
    expect(screen.getByText(/may not support QUERY/i)).toBeTruthy();
  });

  it('stays quiet for other statuses and other methods', () => {
    const { rerender } = render(inspector('QUERY', result()));
    expect(screen.queryByText(/may not support QUERY/i)).toBeNull();

    rerender(inspector('POST', result({ statusCode: 405 })));
    expect(screen.queryByText(/may not support QUERY/i)).toBeNull();
  });
});

describe('Wire audit proxy line', () => {
  it('shows the proxy that was used, or a direct connection', () => {
    const { rerender } = render(
      <WireAuditTab result={result({ proxyUsed: 'http://127.0.0.1:8080' })} />,
    );
    expect(screen.getByText('http://127.0.0.1:8080')).toBeTruthy();

    rerender(<WireAuditTab result={result()} />);
    expect(screen.getByText('Direct connection (no proxy)')).toBeTruthy();
  });
});
