import { resolve } from 'node:path';
import { readFileSync, writeFileSync } from 'node:fs';

import { it, expect, describe } from 'vitest';

import { SCRIPT_TYPINGS } from './scriptTypings';
import { withGeneratedApiReference } from './agentContent';

const CONTENT_DIR = resolve(__dirname, '../../../../internal/commands/content');

/**
 * `guide.md` and `typings.d.ts` are embedded in the Go binary for agents. They are generated
 * from the same sources as the editor (typings, API reference), so a change there fails these
 * tests until `npm run generate:agent-content` rewrites the files.
 */
function checkGenerated(name: string, expected: string) {
  const file = resolve(CONTENT_DIR, name);
  if (process.env.UPDATE_AGENT_CONTENT === '1') writeFileSync(file, expected);

  expect(readFileSync(file, 'utf8')).toBe(expected);
}

describe('content embedded for agents', () => {
  it('typings.d.ts matches the typings the editor uses', () => {
    checkGenerated('typings.d.ts', `${SCRIPT_TYPINGS.trim()}\n`);
  });

  it('guide.md carries the current script API reference', () => {
    const current = readFileSync(resolve(CONTENT_DIR, 'guide.md'), 'utf8');
    checkGenerated('guide.md', withGeneratedApiReference(current));
  });
});
