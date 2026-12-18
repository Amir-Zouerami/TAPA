import { it, expect } from 'vitest';

import { withPreviewCsp } from './htmlPreview';

it('blocks remote subresources', () => {
  const out = withPreviewCsp('<img src="https://evil.test/x.png">');

  expect(out.startsWith('<meta http-equiv="Content-Security-Policy"')).toBe(
    true,
  );
  expect(out).toContain("default-src 'none'");
});
