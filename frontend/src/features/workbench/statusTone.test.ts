import { it, expect } from 'vitest';

import { statusTone } from './statusTone';

it('tones status classes', () => {
  expect(statusTone(0)).toBe('danger');
  expect(statusTone(100)).toBe('info');
  expect(statusTone(204)).toBe('ok');
  expect(statusTone(302)).toBe('warn');
  expect(statusTone(404)).toBe('danger');
  expect(statusTone(500)).toBe('danger');
});
