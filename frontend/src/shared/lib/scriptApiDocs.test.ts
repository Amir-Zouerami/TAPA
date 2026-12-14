import { it, expect, describe } from 'vitest';

import { SCRIPT_API, apiGroupsFor } from './scriptApiDocs';

describe('script API reference', () => {
  it('shows request-changing functions only to pre-request scripts', () => {
    const pre = apiGroupsFor('pre').map((g) => g.title);
    const test = apiGroupsFor('test').map((g) => g.title);

    expect(pre).toContain('Change the outgoing request');
    expect(test).not.toContain('Change the outgoing request');
    expect(test).toContain('Response and tests');
    expect(pre).not.toContain('Response and tests');
  });

  it('documents each function once and fully', () => {
    const signatures = SCRIPT_API.flatMap((g) =>
      g.entries.map((e) => e.signature),
    );

    expect(new Set(signatures).size).toBe(signatures.length);

    for (const group of SCRIPT_API) {
      for (const entry of group.entries) {
        expect(entry.signature.trim()).not.toBe('');
        expect(entry.description.trim()).not.toBe('');
      }
    }
  });
});
