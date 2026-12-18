import { it, expect } from 'vitest';

import { tryPrettyJson } from './prettyJson';

it('formats small json and keeps big ints and invalid input intact', () => {
  expect(tryPrettyJson('{"a":1}')).toBe('{\n  "a": 1\n}');
  expect(tryPrettyJson('{"a":12345678901234567890}')).toBe(
    '{"a":12345678901234567890}',
  );
  expect(tryPrettyJson('nope')).toBe('nope');
});
