import { it, expect } from 'vitest';

import { looksLikeCurl } from './curlPaste';

it('detects curl commands', () => {
  expect(looksLikeCurl('curl https://example.com/a')).toBe(true);
  expect(looksLikeCurl('  CURL -X POST https://x.y')).toBe(true);
  expect(looksLikeCurl('curl ')).toBe(false);
  expect(looksLikeCurl('https://example.com')).toBe(false);
});
