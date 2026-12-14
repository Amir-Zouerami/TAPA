import {
  testName,
  OPERATOR_LABEL,
  type BuilderTest,
} from './testBuilderTypes';
import {
  MARKER,
  BLOCK_END,
  BLOCK_START,
  generateCode,
} from './testBuilderGenerate';

type StoredTest = Omit<BuilderTest, 'id'>;

export interface ParsedScript {
  tests: BuilderTest[];
  /** Everything that is not a builder test, in order, with the block removed. */
  custom: string;
  /** Names of blocks whose code was edited by hand; their code is now part of `custom`. */
  detached: string[];
}

function isStored(value: unknown): value is StoredTest {
  if (typeof value !== 'object' || value === null) return false;

  const v = value as Record<string, unknown>;

  return (
    typeof v.name === 'string' &&
    typeof v.enabled === 'boolean' &&
    typeof v.operator === 'string' &&
    typeof v.value === 'string' &&
    typeof v.target === 'object' &&
    v.target !== null &&
    typeof (v.target as Record<string, unknown>).kind === 'string' &&
    v.operator in OPERATOR_LABEL
  );
}

/** Splits a script into the builder's tests and the rest. Never loses text. */
export function parseScript(original: string): ParsedScript {
  // Windows line endings must not make generated code look edited.
  const script = original.replace(/\r\n?/g, '\n');
  const lines = script.split('\n');
  const start = lines.findIndex((l) => l.trim() === BLOCK_START);
  const end =
    start === -1
      ? -1
      : lines.findIndex((l, i) => i > start && l.trim() === BLOCK_END);

  if (start === -1 || end === -1) {
    // No block: the script is returned exactly as it was written, line endings included.
    return { tests: [], custom: original, detached: [] };
  }

  const inside = lines.slice(start + 1, end);
  const outside = [...lines.slice(0, start), ...lines.slice(end + 1)];

  // Entries begin at each marker line; anything before the first marker is custom text.
  const entries: { meta: string; code: string[] }[] = [];
  const stray: string[] = [];

  for (const line of inside) {
    if (line.startsWith(MARKER))
      entries.push({ meta: line.slice(MARKER.length), code: [] });
    else if (entries.length > 0) entries[entries.length - 1]?.code.push(line);
    else stray.push(line);
  }

  const tests: BuilderTest[] = [];
  const detached: string[] = [];
  const detachedCode: string[] = [];

  for (const entry of entries) {
    const code = entry.code.join('\n').trim();
    let stored: unknown;

    try {
      stored = JSON.parse(entry.meta);
    } catch {
      stored = null;
    }

    if (!isStored(stored)) {
      detachedCode.push(code);
      continue;
    }

    // Ids follow the position, so a row keeps its identity while the script is rewritten.
    const test: BuilderTest = { id: `test-${String(tests.length)}`, ...stored };

    if (generateCode(test).trim() === code) {
      tests.push(test);
    } else {
      detached.push(testName(test));
      detachedCode.push(code);
    }
  }

  const custom = [
    outside.join('\n').trim(),
    stray.join('\n').trim(),
    ...detachedCode,
  ]
    .filter((part) => part !== '')
    .join('\n\n');

  return { tests, custom, detached };
}
