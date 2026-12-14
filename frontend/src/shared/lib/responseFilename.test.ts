import { it, expect, describe } from 'vitest';

import { suggestResponseFilename } from './responseFilename';

const result = (
  url: string,
  contentType: string,
  headers: Record<string, string> = {},
) => ({
  contentType,
  wireAudit: { url } as never,
  headers: Object.entries(headers).map(([key, value], i) => ({
    id: String(i),
    key,
    value,
    enabled: true,
  })),
});

describe('suggestResponseFilename', () => {
  it('prefers the server-provided name', () => {
    expect(
      suggestResponseFilename(
        result('https://x.test/dl', 'application/pdf', {
          'Content-Disposition': 'attachment; filename="report 2026.pdf"',
        }),
      ),
    ).toBe('report 2026.pdf');
  });

  it('decodes the RFC 5987 form', () => {
    expect(
      suggestResponseFilename(
        result('https://x.test/dl', 'text/csv', {
          'content-disposition': "attachment; filename*=UTF-8''na%C3%AFve.csv",
        }),
      ),
    ).toBe('naïve.csv');
  });

  it('falls back to the last URL segment and adds an extension from the type', () => {
    expect(
      suggestResponseFilename(
        result('https://api.test/v1/users/42?token=x', 'application/json'),
      ),
    ).toBe('42.json');
    expect(
      suggestResponseFilename(result('https://x.test/logo.png', 'image/png')),
    ).toBe('logo.png');
  });

  it('uses a generic name when nothing else is known', () => {
    expect(
      suggestResponseFilename(result('https://x.test/', 'application/x-weird')),
    ).toBe('response.bin');
    expect(suggestResponseFilename(result('not a url', 'text/html'))).toBe(
      'response.html',
    );
  });
});
